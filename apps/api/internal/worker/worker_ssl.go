package worker

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/deliver"
	"github.com/checkmeup/checkmeup/internal/httpsafe"
	"github.com/checkmeup/checkmeup/internal/slack"
	"github.com/checkmeup/checkmeup/internal/webhook"
)

// ─── SSL monitor checks ──────────────────────────────────────────────────────

func checkSSLMonitors(ctx context.Context, n Notifiers) {
	monitors, err := n.Queries.ListDueSSLMonitors(ctx)
	if err != nil {
		n.Logger.Error("ssl worker: list due monitors", "err", err)
		return
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, checkConcurrency)
	for _, m := range monitors {
		m := m
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			defer recoverPanic(n.Logger, "ssl check", m.ID)
			checkOneSSLMonitor(ctx, n, m)
		}()
	}
	wg.Wait()
}

func checkOneSSLMonitor(ctx context.Context, n Notifiers, m db.SslMonitor) {
	expiresAt, issuer, daysLeft, err := CheckTLS(m.Hostname)
	// An error right after a working check is checked again about 30 seconds
	// later before the monitor shows Error and loses its expiry date for a day
	// (ADR alerting).
	if err != nil && !m.RecheckPending && m.Status != db.SslMonitorStatusError {
		if err := n.Queries.ScheduleSSLRecheck(ctx, m.ID); err != nil {
			n.Logger.Error("ssl worker: schedule recheck", "monitor_id", m.ID, "err", err)
		}
		return
	}
	result := buildSSLCheckResult(m, expiresAt, issuer, daysLeft, err)

	// The monitor keeps the alert until it is delivered, and it is sent again
	// every 5 minutes meanwhile (PRD alert-delivery). Saved before it is sent,
	// so a quick delivery can't be cleared before it is kept.
	var pending []byte
	if result.alert != nil {
		pending = alertJSON(n, m.ID, *result.alert)
	}
	if _, err := n.Queries.UpdateSSLMonitorCheck(ctx, db.UpdateSSLMonitorCheckParams{
		ID:                  m.ID,
		Status:              result.status,
		ExpiresAt:           result.expiresAtParam,
		Issuer:              result.issuerParam,
		ErrorMsg:            result.errorMsgParam,
		Alerted30d:          result.alerted30d,
		Alerted14d:          result.alerted14d,
		Alerted7d:           result.alerted7d,
		ConsecutiveFailures: result.consecutiveFailures,
		AlertCount:          result.alertCount,
		Alert:               pending,
		// Fine again: an alert still pending reports what no longer holds.
		ClearAlert: result.status == db.SslMonitorStatusUp,
	}); err != nil {
		// No alert without its write (PRD alert-delivery): the monitor stays
		// due, so the next tick checks it again, and an alert sent now would
		// go out again then. No row: paused while it was checked.
		if !errors.Is(err, pgx.ErrNoRows) {
			n.Logger.Error("ssl worker: update check", "monitor_id", m.ID, "err", err)
		}
		return
	}

	if result.recovery == nil && result.alert == nil {
		return
	}
	ref := MonitorRef{Type: "ssl", ID: m.ID}
	// Only the alert is retried; the recovery stays one-shot.
	alertRef := MonitorRef{Type: "ssl", ID: m.ID, Retry: &AlertSource{ID: m.ID, Alert: pending}}
	GoAlert(ctx, func(ctx context.Context) {
		if result.recovery != nil {
			DispatchAlert(ctx, n, m.OrgID, ref, *result.recovery)
		}
		if result.alert != nil && DispatchAlert(ctx, n, m.OrgID, alertRef, *result.alert) {
			if err := n.Queries.ClearSSLPendingAlert(ctx, m.ID); err != nil {
				n.Logger.Error("ssl worker: clear pending alert", "monitor_id", m.ID, "err", err)
			}
		}
	})
}

// sslCheckResult is the outcome of one CheckTLS poll: the fields to
// persist on the monitor row, plus an alert to send when a threshold was
// freshly crossed or a check failed (nil otherwise), and a recovery when a
// check works again after an alerted error.
type sslCheckResult struct {
	status              db.SslMonitorStatus
	expiresAtParam      pgtype.Timestamptz
	issuerParam         pgtype.Text
	errorMsgParam       pgtype.Text
	alerted30d          bool
	alerted14d          bool
	alerted7d           bool
	consecutiveFailures int32
	alertCount          int32
	alert               *AlertMessage
	recovery            *AlertMessage
}

func buildSSLCheckResult(m db.SslMonitor, expiresAt time.Time, issuer string, daysLeft int, checkErr error) sslCheckResult {
	r := sslCheckResult{alerted30d: m.Alerted30d, alerted14d: m.Alerted14d, alerted7d: m.Alerted7d, alertCount: m.AlertCount}

	// An error starts a new incident and alerts at each daily check up to
	// the cap: an expired or invalid certificate fails the handshake, so it
	// never reaches the expiry thresholds below (ADR alerting).
	if checkErr != nil {
		r.status = db.SslMonitorStatusError
		r.errorMsgParam = pgtype.Text{String: checkErr.Error(), Valid: true}
		r.consecutiveFailures = m.ConsecutiveFailures + 1
		if m.Status != db.SslMonitorStatusError {
			r.consecutiveFailures, r.alertCount = 1, 0
		}
		if sslShouldAlert(m, r.alertCount) {
			a := buildSSLErrorAlert(m, checkErr.Error())
			r.alert = &a
			r.alertCount++
		}
		return r
	}

	failures := m.ConsecutiveFailures
	if m.Status == db.SslMonitorStatusError {
		if m.AlertsEnabled && m.AlertCount > 0 {
			a := buildSSLRecoveryAlert(m, m.ConsecutiveFailures)
			r.recovery = &a
		}
		failures, r.alertCount = 0, 0
	}

	r.expiresAtParam = pgtype.Timestamptz{Time: expiresAt, Valid: true}
	r.issuerParam = pgtype.Text{String: issuer, Valid: true}

	switch {
	case daysLeft < 0:
		r.status = db.SslMonitorStatusExpired
	case daysLeft <= int(m.ExpiryThresholds[0]):
		r.status = db.SslMonitorStatusExpiringSoon
	default:
		r.status = db.SslMonitorStatusUp
		// Reset flags, failure counter, and alert count when cert is renewed.
		r.alerted30d, r.alerted14d, r.alerted7d = false, false, false
		r.consecutiveFailures = 0
		r.alertCount = 0
		return r
	}

	r.consecutiveFailures = failures + 1

	// A warning is a scheduled reminder, at most one per threshold, so the
	// alert limit and filter, meant for repeated errors, don't hold it back:
	// a limit of 1 or 2 dropped the most urgent ones (PRD expiry-thresholds).
	if m.AlertsEnabled {
		r.alert = sslThresholdAlert(m, daysLeft, expiresAt, &r.alerted30d, &r.alerted14d, &r.alerted7d)
		if r.alert != nil {
			r.alertCount++
		}
	}
	return r
}

// sslErrorAlertCap is how many error alerts one SSL incident sends, one a
// daily check. It is fixed: the monitor's own alert_after_n_failures and
// max_alerts_per_incident columns are no longer read (ADR alerting) and go in
// a later migration.
const sslErrorAlertCap = 3

// sslShouldAlert applies the monitor's alert switch and the fixed
// per-incident cap to a check error, which has already failed its recheck.
func sslShouldAlert(m db.SslMonitor, alertCount int32) bool {
	return m.AlertsEnabled && alertCount < sslErrorAlertCap
}

func buildSSLErrorAlert(m db.SslMonitor, failureReason string) AlertMessage {
	return buildAlert(alertText{
		Event: "down", MonitorType: "ssl", Name: m.Name,
		Icon: "🔴", Headline: ": certificate check failed",
		Details: []string{codeLine("Host", m.Hostname), "Reason: " + html.EscapeString(failureReason)},
		Subject: "SSL check failed: " + m.Name,
		Reason:  failureReason,
		SMS:     fmt.Sprintf("%s SSL check failed (%s)", m.Name, failureReason),
	})
}

// buildSSLRecoveryAlert reports the downtime in days: SSL monitors keep no
// incident row with a start time, and an error is checked once a day.
func buildSSLRecoveryAlert(m db.SslMonitor, failedChecks int32) AlertMessage {
	downtime := "about 1 day"
	if failedChecks > 1 {
		downtime = fmt.Sprintf("about %d days", failedChecks)
	}
	return buildAlert(alertText{
		Event: "recovery", MonitorType: "ssl", Name: m.Name,
		Icon: "✅", Headline: ": certificate check passes again",
		Details:  []string{codeLine("Host", m.Hostname)},
		Subject:  m.Name + " recovered",
		Downtime: downtime,
		SMS:      fmt.Sprintf("%s SSL check recovered after %s", m.Name, downtime),
	})
}

// sslThresholdAlert returns the alert for a newly crossed expiry threshold
// (crossedExpiryThreshold), or for expiry, setting the matching alerted flags
// so checkOneSSLMonitor only sends one notification per crossing.
func sslThresholdAlert(m db.SslMonitor, daysLeft int, expiresAt time.Time, alerted30d, alerted14d, alerted7d *bool) *AlertMessage {
	if !crossedExpiryThreshold(daysLeft, m.ExpiryThresholds, alerted30d, alerted14d, alerted7d) {
		return nil
	}

	expiresStr := expiresAt.Format("2006-01-02")
	var subject, telegramMsg, emailHTML string
	if daysLeft < 0 {
		subject, telegramMsg, emailHTML = sslExpiredMessages(m, expiresStr)
	} else {
		subject, telegramMsg, emailHTML = sslExpiringSoonMessages(m, daysLeft, expiresStr)
	}

	return &AlertMessage{
		Telegram:     telegramMsg,
		EmailSubject: subject,
		EmailHTML:    emailHTML,
		Webhook: &webhook.Event{
			EventType:   "down",
			MonitorName: m.Name,
			MonitorType: "ssl",
			Reason:      subject,
			Timestamp:   time.Now().UTC().Format(time.RFC3339),
		},
		Slack: slackMsg(slack.DownMessage(m.Name, "ssl", subject)),
		SMS:   TruncateSMS("Checkmeup: " + subject),
	}
}

// crossedExpiryThreshold reports whether daysLeft newly crossed one of an
// SSL or domain monitor's three thresholds (days before expiry, highest
// first; PRD expiry-thresholds), the flags marking the first, second and
// third warned. It warns once, for the lowest threshold crossed, and counts
// every higher one as warned: a monitor first checked at 10 days left with
// 30, 14 and 7 warns for 14, then not for 30 the next day. Expired counts as
// crossing the third, so the SSL expired alert shares its flag.
func crossedExpiryThreshold(daysLeft int, thresholds []int32, first, second, third *bool) bool {
	flags := []*bool{first, second, third}
	lowest := -1
	for i, days := range thresholds {
		if daysLeft <= int(days) {
			lowest = i
		}
	}
	if lowest < 0 || *flags[lowest] {
		return false
	}
	for i := 0; i <= lowest; i++ {
		*flags[i] = true
	}
	return true
}

// sslExpiredMessages/sslExpiringSoonMessages delegate to the shared
// expiredMessages/expiringSoonMessages (worker.go) — mirrored by
// domainExpiredMessages/domainExpiringSoonMessages in worker_domain.go,
// which only differ in Thing/FieldLabel/Target/Emoji.
func sslExpiredMessages(m db.SslMonitor, expiresStr string) (subject, telegramMsg, emailHTML string) {
	return expiredMessages(expiryAlertSubject{Name: m.Name, Thing: "SSL certificate", FieldLabel: "Host", Target: m.Hostname}, expiresStr)
}

func sslExpiringSoonMessages(m db.SslMonitor, daysLeft int, expiresStr string) (subject, telegramMsg, emailHTML string) {
	return expiringSoonMessages(expiryAlertSubject{Name: m.Name, Thing: "SSL certificate", FieldLabel: "Host", Target: m.Hostname, Emoji: "🔐"}, daysLeft, expiresStr)
}

// sharedSSLDialer is the *net.Dialer used for every SSL check, built once
// rather than per call — net.Dialer holds no per-dial mutable state, so one
// instance is safe to reuse across concurrent Dial calls. hostname is
// user-supplied, so it goes through httpsafe.Dialer to block
// loopback/private/link-local/cloud-metadata targets (SSRF).
var sharedSSLDialer = httpsafe.Dialer(deliver.Timeout)

// CheckTLS reads the certificate hostname serves on port 443: its expiry,
// issuer and whole days left. Also behind the public SSL checker (PRD
// free-tools).
func CheckTLS(hostname string) (expiresAt time.Time, issuer string, daysLeft int, err error) {
	conn, err := tls.DialWithDialer(sharedSSLDialer, "tcp", hostname+":443", &tls.Config{
		ServerName: hostname,
		MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		return time.Time{}, "", 0, err
	}
	defer conn.Close() //nolint:errcheck // TLS close errors are not actionable

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return time.Time{}, "", 0, fmt.Errorf("no peer certificates")
	}

	leaf := certs[0]
	expiresAt = leaf.NotAfter
	issuer = leaf.Issuer.CommonName
	daysLeft = int(time.Until(expiresAt).Hours() / 24)
	return expiresAt, issuer, daysLeft, nil
}

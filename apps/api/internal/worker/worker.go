package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/billing"
	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/email"
	"github.com/checkmeup/checkmeup/internal/rdap"
	"github.com/checkmeup/checkmeup/internal/slack"
	"github.com/checkmeup/checkmeup/internal/telegram"
	"github.com/checkmeup/checkmeup/internal/twilio"
	"github.com/checkmeup/checkmeup/internal/webhook"
	"github.com/checkmeup/checkmeup/internal/whois"
)

// Maximum concurrent outbound checks per tick across uptime, SSL, and domain loops.
const checkConcurrency = 50

// Notifiers bundles the dependencies every alert-dispatch and monitor-check
// path needs. Passed as one value (rather than six separate params) to keep
// these functions' parameter counts down — every call site already needs
// the full set together (Lizard_parameter-count-medium).
type Notifiers struct {
	Queries  *db.Queries
	Telegram *telegram.Client
	Mailer   *email.Sender
	Webhook  *webhook.Client
	Slack    *slack.Client
	SMS      *twilio.Client
	RDAP     *rdap.Client
	WHOIS    *whois.Client
	Logger   *slog.Logger

	// DB holds the tick lock (tickLock), so only one process's worker ticks
	// at a time. nil in tests that run the worker alone.
	DB *pgxpool.Pool

	// HTTPClient and TCPDialer back the uptime and port checks respectively.
	// A monitor's Host/URL is user-supplied, so leaving these nil (the
	// production default) wires them through httpsafe.Dialer to block
	// loopback/private/link-local/cloud-metadata targets (SSRF) — see
	// uptimeCheckClient/portCheckDialer. Tests that need to reach a local
	// httptest server set these explicitly to an unguarded client/dialer.
	HTTPClient *http.Client
	TCPDialer  *net.Dialer

	// DNSResolver backs the DNS record check. Unlike HTTPClient/TCPDialer, a
	// DNS lookup never connects to the resolved address (only resolves it),
	// so there's no SSRF surface to guard — nil defaults to net.DefaultResolver
	// in production; tests inject a resolver pointed at a fake DNS server.
	DNSResolver *net.Resolver

	// AppURL is the web app's origin (APP_URL), for the links in the
	// onboarding reminder email.
	AppURL string
}

// stallAfter is how long without a finished tick the health check reports the
// worker stalled (PRD alert-delivery): four 30-second ticks in a row.
const stallAfter = 2 * time.Minute

// lastTickDone is when a tick last finished, in Unix nanoseconds. It starts at
// the process start, so a process just started counts as fresh for stallAfter
// and a deploy, which waits for /up, isn't held up by the first tick.
var lastTickDone = func() *atomic.Int64 {
	var v atomic.Int64
	v.Store(time.Now().UnixNano())
	return &v
}()

// MarkTickFinished records that a tick finished at t.
func MarkTickFinished(t time.Time) { lastTickDone.Store(t.UnixNano()) }

// Stalled reports whether no tick has finished in the last stallAfter: every
// monitor's checks have stopped, or are that late.
func Stalled() bool { return time.Since(time.Unix(0, lastTickDone.Load())) > stallAfter }

// Run starts the background worker loops. Returns when ctx is cancelled,
// after the tick in progress, if any, has finished.
//   - Every 30 s, while this process holds the tick lock: missed-ping detection + uptime HTTP checks
//   - Every 30 s: the onboarding reminder for users 2 days in with no monitor
//   - At start, then every 24 h: ping/check/incident retention cleanup (ADR limits)
func Run(ctx context.Context, n Notifiers) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	lock := &tickLock{pool: n.DB, key: workerLockKey}
	defer lock.release()
	waiting := false
	var pruning sync.WaitGroup
	pruning.Go(func() { pruneDaily(ctx, n.Queries, n.Logger) })
	defer pruning.Wait()
	n.Logger.Info("worker started")
	for {
		select {
		case <-ctx.Done():
			n.Logger.Info("worker stopped")
			return
		case <-ticker.C:
			// The old container's worker still ticks until a deploy stops it.
			// Waiting finishes no tick, so this process's health check fails
			// if that takes longer than stallAfter.
			ok, err := lock.held(ctx)
			if err != nil {
				n.Logger.Error("worker: tick lock", "err", err)
			}
			if !ok {
				if !waiting && err == nil {
					n.Logger.Info("worker: another process's worker is ticking, waiting for it to stop")
				}
				waiting = true
				continue
			}
			waiting = false
			// A tick still running when ctx is cancelled finishes with a
			// context that isn't, so a shutdown doesn't cut its checks off
			// halfway; Run returns once it's done.
			tickCtx := context.WithoutCancel(ctx)
			checkOverdue(tickCtx, n)
			checkStuckCronRuns(tickCtx, n)
			checkUptimeMonitors(tickCtx, n)
			checkSSLMonitors(tickCtx, n)
			checkDomainMonitors(tickCtx, n)
			checkPortMonitors(tickCtx, n)
			checkDNSMonitors(tickCtx, n)
			retryAlerts(tickCtx, n)
			remindOnboarding(tickCtx, n)
			MarkTickFinished(time.Now())
		}
	}
}

// pruneDaily prunes once at start, then every 24 h, until ctx is cancelled.
// It prunes at start because every deploy restarts the process, several
// times a day, and a 24 h ticker alone then never fires. It runs off the tick
// loop because its DELETEs scan whole tables (their indexes lead with
// monitor_id), and checks and alerts mustn't wait on them.
func pruneDaily(ctx context.Context, queries *db.Queries, logger *slog.Logger) {
	defer recoverPanic(logger, "prune", nil)
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		pruneOldPings(ctx, queries, logger)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// AlertMessage carries the per-channel content for a single alert event.
// Exported (along with MonitorRef and DispatchAlert) so handler/ping.go's
// cron-recovery path can route through the same channel dispatch as the
// worker's own down/recovery events, instead of duplicating it.
type AlertMessage struct {
	Telegram     string
	EmailSubject string
	EmailHTML    string
	// Webhook is nil for call sites that haven't been updated to build a
	// structured event — sendToChannel skips the webhook channel type in
	// that case rather than sending an empty payload.
	Webhook *webhook.Event
	// Slack is nil for the same reason as Webhook above.
	Slack *slack.Message
	// SMS is "" for call sites that haven't been updated — sendSMSAlert skips
	// the sms channel type in that case rather than sending an empty text.
	// Always pre-truncated to one SMS segment via TruncateSMS (PRD sms-alerts/1903).
	SMS string
}

// MonitorRef identifies the monitor an alert is for. Bundled into one value
// (rather than two separate params) to keep DispatchAlert's parameter count
// down — every call site already has type+ID as a pair, matching the
// polymorphic monitor_type/monitor_id pattern used at the DB layer (ADR alerting).
type MonitorRef struct {
	Type string
	ID   uuid.UUID
	// Retry is set only by the sends whose alert is retried until delivered
	// (PRD alert-delivery): a down alert, and an SSL or domain one. An SMS
	// that is such an alert's only delivery keeps it, so when the SMS fails at
	// the carrier and its Fallback email fails too, the alert goes back to its
	// retry. Nil for recovery and stuck-run alerts, which stay one-shot.
	Retry *AlertSource
}

// AlertSource is where a retried alert is kept: its incident, or for SSL and
// domain monitors, which keep no incident row, the monitor, with Alert, the
// alert as the monitor keeps it until it is delivered.
type AlertSource struct {
	ID    uuid.UUID
	Alert []byte
}

// DispatchAlert sends msg to every channel attached to the monitor, logging
// per-channel failures without aborting the others. If the monitor has no
// attached, enabled channels — or every attached channel failed to deliver
// (wrong number, exhausted SMS credit once ADR billing ships, provider outage,
// etc.) — it falls back to emailing every user in the org instead of staying
// silent (ADR alerting) — a monitor always has somewhere to send an alert.
// Reports whether the alert was delivered at all — per ADR alerting / PRD notification-channels,
// the per-incident alert cap counts one notification event regardless of how
// many channels (or the fallback) it went out on.
func DispatchAlert(ctx context.Context, n Notifiers, orgID uuid.UUID, mon MonitorRef, msg AlertMessage) bool {
	msg = withMonitorProject(ctx, n, orgID, mon, msg)

	channels, err := n.Queries.ListMonitorNotificationChannels(ctx, db.ListMonitorNotificationChannelsParams{
		MonitorType: mon.Type, MonitorID: mon.ID,
	})
	if err != nil {
		n.Logger.Error("worker: list monitor notification channels", "monitor_id", mon.ID, "err", err)
		return false
	}

	// SMS goes last: an SMS Twilio accepts can still fail at the carrier, so
	// whether it was the alert's only delivery has to be known when it's
	// sent, for the status callback to send the fallback email then.
	sent := false
	for _, c := range channels {
		if c.Type != db.NotificationChannelTypeSms && sendToChannel(ctx, n, c, msg, mon.ID) {
			sent = true
		}
	}
	for _, c := range channels {
		if c.Type == db.NotificationChannelTypeSms && sendSMSAlert(ctx, n, c, msg, mon, !sent) {
			sent = true
		}
	}
	if !sent {
		return dispatchFallbackEmail(ctx, n, orgID, msg, mon.ID)
	}
	return sent
}

// recoverPanic, deferred in each goroutine the worker starts, logs a panic
// instead of letting it crash the process: one monitor's check or alert
// would otherwise stop every monitor's checks and alerts with it. id names
// the monitor or run, nil when there is none.
func recoverPanic(logger *slog.Logger, what string, id any) {
	if v := recover(); v != nil {
		logger.Error("worker: panic in "+what, "id", id, "panic", v, "stack", string(debug.Stack()))
	}
}

// alertsSending counts the alert sends GoAlert has started and not yet
// finished; alertsDone is signalled when it drops to zero. A WaitGroup can't
// take a new Add while a Wait from an earlier round may still be returning.
var (
	alertsMu      sync.Mutex
	alertsSending int
	alertsDone    = sync.NewCond(&alertsMu)
)

// GoAlert runs send, which dispatches an alert, in its own goroutine, with a
// context that keeps ctx's values but not its cancellation: a channel that
// takes its full deliver.Timeout to answer then holds up neither the tick's
// other checks nor a ping's response, and a cron job that hangs up on its ping
// doesn't cancel the alert (PRD webhook-alerts). Whatever depends on the
// alert going out, such as counting it toward the incident's cap, goes inside
// send, and so do alerts that must arrive in order.
func GoAlert(ctx context.Context, send func(ctx context.Context)) {
	ctx = context.WithoutCancel(ctx)
	alertsMu.Lock()
	alertsSending++
	alertsMu.Unlock()
	go func() {
		defer recoverPanic(slog.Default(), "alert", nil)
		defer func() {
			alertsMu.Lock()
			if alertsSending--; alertsSending == 0 {
				alertsDone.Broadcast()
			}
			alertsMu.Unlock()
		}()
		send(ctx)
	}()
}

// WaitForAlerts blocks until every alert GoAlert started has been sent.
// Tests call it before checking what an alert did.
func WaitForAlerts() {
	alertsMu.Lock()
	defer alertsMu.Unlock()
	for alertsSending > 0 {
		alertsDone.Wait()
	}
}

// withMonitorProject names the monitor's project in msg (ADR alerting), looked
// up here, once per alert, rather than in every monitor type's worker query.
// A monitor without a project, or a failed lookup, leaves msg as it is: the
// alert still goes out.
func withMonitorProject(ctx context.Context, n Notifiers, orgID uuid.UUID, mon MonitorRef, msg AlertMessage) AlertMessage {
	p, err := n.Queries.GetMonitorProject(ctx, db.GetMonitorProjectParams{OrgID: orgID, MonitorType: mon.Type, MonitorID: mon.ID})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			n.Logger.Error("worker: look up monitor project", "monitor_id", mon.ID, "err", err)
		}
		return msg
	}
	return projectAlert(msg, p.ID.String(), p.Name)
}

// projectAlert puts "[name] " before the monitor name on every channel and
// the project on the webhook event. Every Telegram and email body starts
// "<icon> <b>monitor</b>", so the prefix goes before the first <b>.
func projectAlert(msg AlertMessage, id, name string) AlertMessage {
	htmlPrefix := "[" + html.EscapeString(name) + "] "
	msg.Telegram = insertBeforeBold(msg.Telegram, htmlPrefix)
	msg.EmailHTML = insertBeforeBold(msg.EmailHTML, htmlPrefix)
	msg.EmailSubject = "[" + name + "] " + msg.EmailSubject
	if msg.Webhook != nil {
		ev := *msg.Webhook
		ev.ProjectID, ev.ProjectName = id, name
		msg.Webhook = &ev
	}
	if msg.Slack != nil {
		msg.Slack = slackMsg(msg.Slack.WithProject(name))
	}
	if msg.SMS != "" {
		msg.SMS = TruncateSMS("Checkmeup: [" + name + "] " + strings.TrimPrefix(msg.SMS, "Checkmeup: "))
	}
	return msg
}

// insertBeforeBold inserts prefix before s's first <b>, or before s when it
// has none.
func insertBeforeBold(s, prefix string) string {
	i := strings.Index(s, "<b>")
	if i < 0 {
		return prefix + s
	}
	return s[:i] + prefix + s[i:]
}

// sendToChannel delivers msg via a single channel's provider, logging (not
// returning) a failure so DispatchAlert can keep trying the rest.
func sendToChannel(ctx context.Context, n Notifiers, c db.NotificationChannel, msg AlertMessage, monitorID uuid.UUID) bool {
	switch c.Type {
	case db.NotificationChannelTypeTelegram:
		chatID := channelConfigValue(c.Config, "chatId")
		if chatID == "" {
			return false
		}
		if err := n.Telegram.SendMessage(chatID, msg.Telegram); err != nil {
			n.Logger.Error("worker: send telegram alert", "monitor_id", monitorID, "channel_id", c.ID, "err", err)
			return false
		}
		return true
	case db.NotificationChannelTypeEmail:
		addr := channelConfigValue(c.Config, "email")
		if addr == "" {
			return false
		}
		if err := n.Mailer.SendAlertEmail(addr, msg.EmailSubject, msg.EmailHTML); err != nil {
			n.Logger.Error("worker: send email alert", "monitor_id", monitorID, "channel_id", c.ID, "err", err)
			return false
		}
		return true
	case db.NotificationChannelTypeWebhook:
		return sendWebhookAlert(ctx, n, c, msg, monitorID)
	case db.NotificationChannelTypeSlack:
		return sendSlackAlert(ctx, n, c, msg, monitorID)
	}
	return false
}

// sendWebhookAlert POSTs msg.Webhook to the channel's configured URL and
// records the delivery outcome on the channel row (PRD webhook-alerts) regardless of
// success — "Last delivery: failed, 500, 2 min ago" needs a result even
// when nothing else attached to the monitor succeeded either.
func sendWebhookAlert(ctx context.Context, n Notifiers, c db.NotificationChannel, msg AlertMessage, monitorID uuid.UUID) bool {
	if msg.Webhook == nil {
		return false
	}
	url := channelConfigValue(c.Config, "url")
	if url == "" {
		return false
	}
	secret := channelConfigValue(c.Config, "secret")

	statusCode, sendErr := n.Webhook.Send(url, secret, *msg.Webhook)

	status, detail := "success", fmt.Sprintf("%d", statusCode)
	if sendErr != nil {
		status = "failed"
		if statusCode == 0 {
			detail = "timeout / connection error"
		}
	}
	if err := n.Queries.UpdateNotificationChannelDelivery(ctx, db.UpdateNotificationChannelDeliveryParams{
		ID:                 c.ID,
		LastDeliveryStatus: pgtype.Text{String: status, Valid: true},
		LastDeliveryDetail: pgtype.Text{String: detail, Valid: true},
	}); err != nil {
		n.Logger.Error("worker: record webhook delivery status", "channel_id", c.ID, "err", err)
	}

	if sendErr != nil {
		n.Logger.Error("worker: send webhook alert", "monitor_id", monitorID, "channel_id", c.ID, "status_code", statusCode, "err", sendErr)
		return false
	}
	return true
}

// sendSlackAlert POSTs msg.Slack to the channel's configured Incoming Webhook
// URL and records the delivery outcome on the channel row (PRD slack-alerts), mirroring
// sendWebhookAlert's fire-and-forget, no-retry pattern.
func sendSlackAlert(ctx context.Context, n Notifiers, c db.NotificationChannel, msg AlertMessage, monitorID uuid.UUID) bool {
	if msg.Slack == nil {
		return false
	}
	url := channelConfigValue(c.Config, "url")
	if url == "" {
		return false
	}

	statusCode, sendErr := n.Slack.Send(url, *msg.Slack)

	status, detail := "success", fmt.Sprintf("%d", statusCode)
	if sendErr != nil {
		status = "failed"
		if statusCode == 0 {
			detail = "timeout / connection error"
		}
	}
	if err := n.Queries.UpdateNotificationChannelDelivery(ctx, db.UpdateNotificationChannelDeliveryParams{
		ID:                 c.ID,
		LastDeliveryStatus: pgtype.Text{String: status, Valid: true},
		LastDeliveryDetail: pgtype.Text{String: detail, Valid: true},
	}); err != nil {
		n.Logger.Error("worker: record slack delivery status", "channel_id", c.ID, "err", err)
	}

	if sendErr != nil {
		n.Logger.Error("worker: send slack alert", "monitor_id", monitorID, "channel_id", c.ID, "status_code", statusCode, "err", sendErr)
		return false
	}
	return true
}

// consumeSMSCredit enforces the org's monthly SMS credit quota (ADR billing)
// before a send is attempted — 1 credit per send in this simplified,
// unweighted pass (no per-destination cost band yet). Returns false and
// records a delivery failure if the org has no credit left this month,
// leaving DispatchAlert's existing fallback-email path (worker.go's
// DispatchAlert, once every attached channel including this one fails to
// deliver) as the safety net, same as any other sms send failure.
func consumeSMSCredit(ctx context.Context, n Notifiers, c db.NotificationChannel) bool {
	plan, err := n.Queries.GetOrgPlan(ctx, c.OrgID)
	if err != nil {
		n.Logger.Error("worker: get org plan for sms credit check", "channel_id", c.ID, "err", err)
		return false
	}
	limit := billing.GetLimits(plan).SMSCredits

	// CreditCost is hardcoded to 1 in this pass (no per-destination cost
	// band yet — ADR billing's "Implementation note"); a future weighted-cost
	// lookup would compute this from the phone number's E.164 calling code
	// instead.
	_, err = n.Queries.ConsumeSMSCredit(ctx, db.ConsumeSMSCreditParams{ID: c.OrgID, CreditCost: 1, CreditLimit: int32(limit)})
	if err != nil {
		status, detail := "failed", "sms credit quota exhausted"
		if !errors.Is(err, pgx.ErrNoRows) {
			n.Logger.Error("worker: consume sms credit", "channel_id", c.ID, "err", err)
			detail = "internal error checking sms credit"
		}
		if updErr := n.Queries.UpdateNotificationChannelDelivery(ctx, db.UpdateNotificationChannelDeliveryParams{
			ID:                 c.ID,
			LastDeliveryStatus: pgtype.Text{String: status, Valid: true},
			LastDeliveryDetail: pgtype.Text{String: detail, Valid: true},
		}); updErr != nil {
			n.Logger.Error("worker: record sms delivery status", "channel_id", c.ID, "err", updErr)
		}
		return false
	}
	return true
}

// sendSMSAlert texts msg.SMS to the channel's configured phone number via
// Twilio and records the delivery outcome on the channel row (PRD sms-alerts),
// mirroring sendWebhookAlert/sendSlackAlert's fire-and-forget, no-retry
// pattern. Opt-out compliance is handled entirely by the in-app channel
// toggle, not by anything here (ADR alerting) — a bounce from a number that
// opted out via STOP on a two-way sender just comes back as an ordinary
// delivery failure below, same as a carrier rejection or invalid number.
//
// An accepted SMS is kept by its SID until Twilio's status callback reports
// how it ended (HandleSMSStatus). onlyDelivery — nothing else delivered the
// alert — stores the fallback email with it, sent if the SMS fails after all,
// and mon's retry source, which the alert goes back to if that fails too.
func sendSMSAlert(ctx context.Context, n Notifiers, c db.NotificationChannel, msg AlertMessage, mon MonitorRef, onlyDelivery bool) bool {
	if msg.SMS == "" {
		return false
	}
	phone := channelConfigValue(c.Config, "phone_number")
	if phone == "" {
		return false
	}

	if !consumeSMSCredit(ctx, n, c) {
		return false
	}

	sid, statusCode, sendErr := n.SMS.Send(phone, msg.SMS)

	status, detail := "success", fmt.Sprintf("%d", statusCode)
	if sendErr != nil {
		status = "failed"
		var apiErr *twilio.APIError
		switch {
		case statusCode == 0:
			detail = "timeout / connection error"
		case errors.As(sendErr, &apiErr):
			// PRD sms-alerts: Settings shows why Twilio refused it.
			detail = fmt.Sprintf("%d: %s", statusCode, apiErr.Message)
		}
	}
	if err := n.Queries.UpdateNotificationChannelDelivery(ctx, db.UpdateNotificationChannelDeliveryParams{
		ID:                 c.ID,
		LastDeliveryStatus: pgtype.Text{String: status, Valid: true},
		LastDeliveryDetail: pgtype.Text{String: detail, Valid: true},
	}); err != nil {
		n.Logger.Error("worker: record sms delivery status", "channel_id", c.ID, "err", err)
	}

	if sendErr != nil {
		n.Logger.Error("worker: send sms alert", "monitor_id", mon.ID, "channel_id", c.ID, "status_code", statusCode, "err", sendErr)
		return false
	}
	if sid != "" {
		recordSMSMessage(ctx, n, c, sid, msg, mon, onlyDelivery)
	}
	return true
}

// recordSMSMessage keeps an accepted SMS by its SID until Twilio's status
// callback reports how it ended (HandleSMSStatus). As the alert's only
// delivery it keeps the Fallback email, and, for an alert that retries, the
// source a failed one hands the alert back to (PRD alert-delivery).
func recordSMSMessage(ctx context.Context, n Notifiers, c db.NotificationChannel, sid string, msg AlertMessage, mon MonitorRef, onlyDelivery bool) {
	params := db.InsertSMSMessageParams{Sid: sid, OrgID: c.OrgID, ChannelID: c.ID}
	if onlyDelivery {
		params.FallbackSubject = pgtype.Text{String: msg.EmailSubject, Valid: true}
		params.FallbackHtml = pgtype.Text{String: msg.EmailHTML, Valid: true}
		if mon.Retry != nil {
			params.MonitorType = pgtype.Text{String: mon.Type, Valid: true}
			params.AlertSourceID = pgtype.UUID{Bytes: mon.Retry.ID, Valid: true}
			params.Alert = mon.Retry.Alert
		}
	}
	if err := n.Queries.InsertSMSMessage(ctx, params); err != nil {
		n.Logger.Error("worker: record sms message", "channel_id", c.ID, "sid", sid, "err", err)
	}
}

// dispatchFallbackEmail emails every user in the org when a monitor has no
// attached channels. Every org has exactly one user today (PRD team-management team
// invites aren't built), but this is written against org_id rather than a
// single user so it doesn't need touching when that ships.
func dispatchFallbackEmail(ctx context.Context, n Notifiers, orgID uuid.UUID, msg AlertMessage, monitorID uuid.UUID) bool {
	emails, err := n.Queries.ListOrgUserEmails(ctx, orgID)
	if err != nil {
		n.Logger.Error("worker: list org user emails", "org_id", orgID, "err", err)
		return false
	}
	sent := false
	for _, addr := range emails {
		if err := n.Mailer.SendAlertEmail(addr, msg.EmailSubject, msg.EmailHTML); err != nil {
			n.Logger.Error("worker: send fallback alert email", "monitor_id", monitorID, "err", err)
			continue
		}
		sent = true
	}
	return sent
}

// expiryAlertSubject describes the per-monitor-type wording for
// expiredMessages/expiringSoonMessages below, shared by the SSL and domain
// checks — both follow the same three-threshold pattern
// (crossedExpiryThreshold) and only differ in what's being checked and which
// field to display.
type expiryAlertSubject struct {
	Name       string // monitor name
	Thing      string // "SSL certificate" / "domain registration"
	FieldLabel string // "Host" / "Domain"
	Target     string // the checked value: hostname / domain
	Emoji      string // expiringSoonMessages' icon: "🔐" / "🌐" (expiredMessages always uses 🔴)
}

// expiredMessages builds the DOWN alert text for an expiry-threshold check
// (SSL/domain) that has already lapsed, distinct from expiringSoonMessages'
// "expires in N days" phrasing.
func expiredMessages(s expiryAlertSubject, expiresStr string) (subject, telegramMsg, emailHTML string) {
	subject = fmt.Sprintf("DOWN: %s %s expired", s.Name, s.Thing)
	telegramMsg = fmt.Sprintf("🔴 <b>%s</b> %s has <b>expired</b>\n\n%s: <code>%s</code>\nExpired: %s",
		s.Name, s.Thing, s.FieldLabel, s.Target, expiresStr)
	emailHTML = fmt.Sprintf("<p>🔴 <b>%s</b> %s has <b>expired</b></p><p>%s: <code>%s</code><br>Expired: %s</p>",
		s.Name, s.Thing, s.FieldLabel, s.Target, expiresStr)
	return
}

// expiringSoonMessages builds the threshold-crossing alert text for an
// expiry-threshold check (SSL/domain) still ahead of expiry.
func expiringSoonMessages(s expiryAlertSubject, daysLeft int, expiresStr string) (subject, telegramMsg, emailHTML string) {
	subject = fmt.Sprintf("%s %s expires in %d days", s.Name, s.Thing, daysLeft)
	telegramMsg = fmt.Sprintf("%s <b>%s</b> %s expires in <b>%d days</b>\n\n%s: <code>%s</code>\nExpires: %s",
		s.Emoji, s.Name, s.Thing, daysLeft, s.FieldLabel, s.Target, expiresStr)
	emailHTML = fmt.Sprintf("<p>%s <b>%s</b> %s expires in <b>%d days</b></p><p>%s: <code>%s</code><br>Expires: %s</p>",
		s.Emoji, s.Name, s.Thing, daysLeft, s.FieldLabel, s.Target, expiresStr)
	return
}

// alertText is what one down or recovery alert says; buildAlert renders it
// into every channel's format, so a monitor type only supplies its wording.
type alertText struct {
	Event       string // "down" / "recovery"
	MonitorType string
	Name        string // monitor name
	Icon        string
	// Headline follows the bold monitor name, with its own separator:
	// " is down", ": port unexpectedly open".
	Headline string
	// Details are HTML-safe "Label: value" lines under the headline, joined
	// by a newline for Telegram and <br> for email.
	Details []string
	Subject string
	Reason  string // down: the webhook and Slack reason
	// Downtime is the recovery's webhook and Slack downtime.
	Downtime string
	SMS      string // without the "Checkmeup: " prefix
}

func buildAlert(a alertText) AlertMessage {
	slackMessage := slack.DownMessage(a.Name, a.MonitorType, a.Reason)
	if a.Event == "recovery" {
		slackMessage = slack.RecoveryMessage(a.Name, a.MonitorType, a.Downtime)
	}
	return AlertMessage{
		Telegram:     fmt.Sprintf("%s <b>%s</b>%s\n\n%s", a.Icon, a.Name, a.Headline, strings.Join(a.Details, "\n")),
		EmailSubject: a.Subject,
		EmailHTML:    fmt.Sprintf("<p>%s <b>%s</b>%s</p><p>%s</p>", a.Icon, a.Name, a.Headline, strings.Join(a.Details, "<br>")),
		Webhook: &webhook.Event{
			EventType:        a.Event,
			MonitorName:      a.Name,
			MonitorType:      a.MonitorType,
			Reason:           a.Reason,
			DowntimeDuration: a.Downtime,
			Timestamp:        time.Now().UTC().Format(time.RFC3339),
		},
		Slack: &slackMessage,
		SMS:   TruncateSMS("Checkmeup: " + a.SMS),
	}
}

// backUpAlert is the recovery alert of the monitor types whose recovery
// reads "is back up" (uptime, port, DNS).
func backUpAlert(monitorType, name, downtime string, details ...string) AlertMessage {
	return buildAlert(alertText{
		Event: "recovery", MonitorType: monitorType, Name: name,
		Icon: "✅", Headline: " is back up", Details: details,
		Subject:  name + " recovered",
		Downtime: downtime,
		SMS:      fmt.Sprintf("%s recovered after %s downtime", name, downtime),
	})
}

// codeLine is a details line whose value shows as code.
func codeLine(label, value string) string {
	return fmt.Sprintf("%s: <code>%s</code>", label, value)
}

// slackMsg returns a pointer to msg so it can be stored in AlertMessage.Slack
// without requiring the caller to take the address of a slack.Message literal.
func slackMsg(msg slack.Message) *slack.Message { return &msg }

// channelConfigValue reads a single string field out of a channel's config
// JSONB blob — e.g. "chatId" for telegram, "email" for email.
func channelConfigValue(raw []byte, key string) string {
	var cfg map[string]string
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return ""
	}
	return strings.TrimSpace(cfg[key])
}

// FormatDuration renders d as "1h 2m" / "2m 3s" / "3s" for downtime
// durations in alert messages. Exported so handler/ping.go's cron-recovery
// path (which needs the same formatting for its webhook event) doesn't
// duplicate it.
func FormatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// smsSegmentLimit is the length of a single GSM-7 SMS segment. Messages
// longer than this are truncated (PRD sms-alerts) rather than silently
// split across extra segments, which would multiply per-message cost.
const smsSegmentLimit = 160

// TruncateSMS trims s to fit a single SMS segment, ending it in three dots if
// anything had to be cut: "..." rather than "…", which isn't GSM-7 and would
// halve the segment it was cut to fit (ADR alerting). Exported so handler/ping.go's cron-recovery path
// (built outside worker.go's build*Alert functions) applies the same rule.
// Truncates by rune, not byte, so a monitor name containing multi-byte
// characters can't be cut mid-character.
func TruncateSMS(s string) string {
	runes := []rune(s)
	if len(runes) <= smsSegmentLimit {
		return s
	}
	return string(runes[:smsSegmentLimit-3]) + "..."
}

// HandleSMSStatus acts on a status callback Twilio sent for an alert SMS
// (ADR alerting). Only a final status acts, and only once per message:
// delivered records success on the channel; failed or undelivered records
// the failure and, when the SMS was the alert's only delivery, emails every
// user in the org instead. Reports whether that fallback email went out. When
// it doesn't, an alert that is retried goes back to its retry (handBack).
func HandleSMSStatus(ctx context.Context, n Notifiers, sid, status, errorCode string) bool {
	if status != "delivered" && status != "failed" && status != "undelivered" {
		return false
	}
	// Not cancelled with the callback's request: once TakeSMSMessage has
	// deleted the row, its Fallback email and hand-back must finish, or the
	// alert is lost. Twilio drops the request after about 15 s, and a
	// Fallback email can take up to a minute to fail.
	ctx = context.WithoutCancel(ctx)
	m, err := n.Queries.TakeSMSMessage(ctx, sid)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			n.Logger.Error("worker: take sms message", "sid", sid, "err", err)
		}
		return false
	}

	deliveryStatus, detail := "success", status
	if status != "delivered" {
		deliveryStatus = "failed"
		if errorCode != "" {
			detail = fmt.Sprintf("%s (error %s)", status, errorCode)
		}
	}
	if err := n.Queries.UpdateNotificationChannelDelivery(ctx, db.UpdateNotificationChannelDeliveryParams{
		ID:                 m.ChannelID,
		LastDeliveryStatus: pgtype.Text{String: deliveryStatus, Valid: true},
		LastDeliveryDetail: pgtype.Text{String: detail, Valid: true},
	}); err != nil {
		n.Logger.Error("worker: record sms delivery status", "channel_id", m.ChannelID, "err", err)
	}

	if deliveryStatus == "success" || !m.FallbackSubject.Valid {
		return false
	}
	n.Logger.Warn("worker: sms alert failed after send, emailing the org", "channel_id", m.ChannelID, "sid", sid, "status", detail)
	if dispatchFallbackEmail(ctx, n, m.OrgID, AlertMessage{EmailSubject: m.FallbackSubject.String, EmailHTML: m.FallbackHtml.String}, uuid.Nil) {
		return true
	}
	if m.MonitorType.Valid {
		handBack(ctx, n, sid, m)
	}
	return false
}

// handBack undoes the delivery of the alert an SMS was the only delivery of,
// once the SMS and its Fallback email both failed, so the alert's retry sends
// it again. One that can't be undone yet, as when this callback came before
// the alert was counted delivered, is kept for the worker to undo on its next
// tick (undoPendingDeliveries). If even that fails, the alert stays lost, and
// only logged.
func handBack(ctx context.Context, n Notifiers, sid string, m db.TakeSMSMessageRow) {
	undone, err := undoDelivery(ctx, n, smsHandBack{
		OrgID: m.OrgID, MonitorType: m.MonitorType.String, SourceID: m.AlertSourceID.Bytes, Alert: m.Alert, SentAt: m.CreatedAt,
	})
	if err != nil {
		n.Logger.Error("worker: hand alert back to its retry", "sid", sid, "err", err)
	}
	if undone {
		n.Logger.Warn("worker: sms alert and its fallback email failed, alert handed back to its retry", "sid", sid, "monitor_type", m.MonitorType.String)
		return
	}
	if err := n.Queries.KeepSMSUndoPending(ctx, db.KeepSMSUndoPendingParams{
		Sid: sid, OrgID: m.OrgID, ChannelID: m.ChannelID,
		MonitorType: m.MonitorType, AlertSourceID: m.AlertSourceID, Alert: m.Alert, CreatedAt: m.CreatedAt,
	}); err != nil {
		n.Logger.Error("worker: keep sms message for its undo", "sid", sid, "err", err)
	}
}

func pruneOldPings(ctx context.Context, queries *db.Queries, logger *slog.Logger) {
	if err := queries.DeleteOldCronPings(ctx); err != nil {
		logger.Error("worker: prune old pings", "err", err)
	} else {
		logger.Info("worker: pruned cron_pings older than 30 days")
	}
	if err := queries.DeleteOldCronRuns(ctx); err != nil {
		logger.Error("worker: prune old cron runs", "err", err)
	} else {
		logger.Info("worker: pruned cron_runs older than 30 days")
	}
	if err := queries.DeleteOldUptimeChecks(ctx); err != nil {
		logger.Error("worker: prune old uptime checks", "err", err)
	} else {
		logger.Info("worker: pruned uptime_checks older than 90 days")
	}
	if err := queries.DeleteOldSMSMessages(ctx); err != nil {
		logger.Error("worker: prune old sms messages", "err", err)
	} else {
		logger.Info("worker: pruned sms_messages older than 7 days")
	}
	if err := queries.DeleteOldPortChecks(ctx); err != nil {
		logger.Error("worker: prune old port checks", "err", err)
	} else {
		logger.Info("worker: pruned port_checks older than 90 days")
	}
	if err := queries.DeleteOldDNSChecks(ctx); err != nil {
		logger.Error("worker: prune old dns checks", "err", err)
	} else {
		logger.Info("worker: pruned dns_checks older than 90 days")
	}
	if err := queries.DeleteOldSSLStatusChanges(ctx); err != nil {
		logger.Error("worker: prune old ssl status changes", "err", err)
	} else {
		logger.Info("worker: pruned ssl_status_changes older than 90 days")
	}
	if err := queries.DeleteOldDomainStatusChanges(ctx); err != nil {
		logger.Error("worker: prune old domain status changes", "err", err)
	} else {
		logger.Info("worker: pruned domain_status_changes older than 90 days")
	}
	if err := queries.DeleteOldStatusPageIncidents(ctx); err != nil {
		logger.Error("worker: prune old status page incidents", "err", err)
	} else {
		logger.Info("worker: pruned resolved status_page_incidents older than 90 days")
	}
}

// The remaining monitor-type-specific check loops (cron, uptime, SSL, domain,
// port, dns) live in worker_<type>.go — split out of this file so each check loop
// is reviewable on its own (architecture-guardrails audit: this file alone
// was ~1070 logical lines). checkConcurrency, Notifiers, AlertMessage,
// MonitorRef, DispatchAlert, and the helpers above are shared by all of them.

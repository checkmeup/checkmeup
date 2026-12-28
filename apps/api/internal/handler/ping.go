package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/email"
	"github.com/checkmeup/checkmeup/internal/slack"
	"github.com/checkmeup/checkmeup/internal/telegram"
	"github.com/checkmeup/checkmeup/internal/twilio"
	"github.com/checkmeup/checkmeup/internal/webhook"
	"github.com/checkmeup/checkmeup/internal/worker"
)

// Caps on ping query-string metadata (e.g. ?build=142&state=success from a
// CI job) so a chatty caller can't bloat cron_pings storage — see ADR limits's
// retention math, which assumed near-empty rows.
const (
	maxPingMetadataPairs    = 20
	maxPingMetadataKeyLen   = 64
	maxPingMetadataValueLen = 256
)

type PingHandler struct {
	queries *db.Queries
	tg      *telegram.Client
	mailer  *email.Sender
	wh      *webhook.Client
	sl      *slack.Client
	sm      *twilio.Client
}

func NewPingHandler(pool *pgxpool.Pool, tg *telegram.Client, mailer *email.Sender, wh *webhook.Client, sl *slack.Client, sm *twilio.Client) *PingHandler {
	return &PingHandler{queries: db.New(pool), tg: tg, mailer: mailer, wh: wh, sl: sl, sm: sm}
}

// ReceivePing handles GET /ping/{token}
// Always returns 200 so the calling job never fails due to monitoring being down.
// Returns 404 only when the token has been deleted (monitor no longer exists).
func (h *PingHandler) ReceivePing(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")

	monitor, ok := h.monitorByToken(w, r, token)
	if !ok {
		return
	}

	now := time.Now().UTC()
	sourceIP := realIP(r)

	// Close a matching open run (ADR workers/PRD zombie-job-detection) before recording the ping,
	// so run_started_at can be stamped on the same row. ErrNoRows just means
	// this monitor never sent a start ping (or this completion has none to
	// match) — accepted as-is, not an error (PRD zombie-job-detection's opt-in requirement).
	var runStartedAt pgtype.Timestamptz
	closedRun, closeErr := h.queries.CompleteCronRun(r.Context(), monitor.ID)
	if closeErr == nil {
		runStartedAt = closedRun.StartedAt
	}

	// A failed history row doesn't lose the ping: the monitor is still marked
	// up below, or it would alert for a job that ran (PRD alert-delivery).
	if _, err := h.queries.CreateCronPing(r.Context(), db.CreateCronPingParams{
		MonitorID:    monitor.ID,
		SourceIp:     sourceIP,
		Metadata:     buildPingMetadata(r),
		RunStartedAt: runStartedAt,
	}); err != nil {
		slog.Default().Error("ping: record ping", "monitor_id", monitor.ID, "err", err)
	}

	// Don't update next_ping_at for paused monitors; the worker ignores them anyway.
	recovered := false
	if monitor.Status != db.MonitorStatusPaused {
		nextPing := worker.NextPing(monitor.Schedule, now, int(monitor.GracePeriodMins))
		// Marks the monitor up and resolves its incident in one statement, so a
		// failure leaves both for the next ping (PRD alert-delivery).
		up, err := h.queries.UpdateCronMonitorPing(r.Context(), db.UpdateCronMonitorPingParams{
			ID:         monitor.ID,
			OrgID:      monitor.OrgID,
			LastPingAt: pgtype.Timestamptz{Time: now, Valid: true},
			NextPingAt: pgtype.Timestamptz{Time: nextPing, Valid: true},
		})
		if err != nil {
			slog.Default().Error("ping: mark monitor up", "monitor_id", monitor.ID, "err", err)
		}
		// An incident left open on a monitor that wasn't down is resolved
		// silently, as the worker does (trackUp).
		if err == nil && up.WasDown && up.IncidentStartedAt.Valid {
			h.sendCronRecoveryAlert(r.Context(), monitor, now.Sub(up.IncidentStartedAt.Time))
			recovered = true
		}
	}

	// Zombie recovery (PRD zombie-job-detection): this completion closed a run that had
	// already crossed max_duration_mins and fired a stuck-run alert. When the
	// monitor's own recovery just went out (the stuck run took it down), that
	// one alert says it.
	if closeErr == nil && closedRun.AlertedAt.Valid && !recovered {
		h.sendStuckRunRecoveryAlert(r.Context(), monitor, closedRun, "completed")
	}

	w.WriteHeader(http.StatusOK)
}

// ReceivePingStart handles GET /ping/{token}/start (ADR workers, PRD zombie-job-detection).
// Always returns 200, same "must never fail the caller" rule as the
// completion ping. Deliberately does not touch last_ping_at/next_ping_at/
// status — those stay owned entirely by the completion ping, so a monitor
// that never calls this endpoint keeps exactly today's single-ping behavior.
func (h *PingHandler) ReceivePingStart(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")

	monitor, ok := h.monitorByToken(w, r, token)
	if !ok {
		return
	}

	// Supersede (PRD zombie-job-detection): this start ping closes every run
	// still open. If one had already fired a stuck-run alert, resolve it now
	// rather than waiting on a completion ping that may never arrive; one
	// recovery covers them all.
	closed, err := h.queries.CloseOpenCronRuns(r.Context(), monitor.ID)
	if err != nil {
		slog.Default().Error("ping: close open cron runs", "monitor_id", monitor.ID, "err", err)
	}
	// A down monitor stays down until a completion ping, whose recovery then
	// covers the stuck run: a "recovered" now would contradict its status.
	for _, prevRun := range closed {
		if prevRun.AlertedAt.Valid && monitor.Status != db.MonitorStatusDown {
			h.sendStuckRunRecoveryAlert(r.Context(), monitor, prevRun, "superseded by a new run")
			break
		}
	}

	if _, err := h.queries.CreateCronRun(r.Context(), monitor.ID); err != nil {
		slog.Default().Error("ping: create cron run", "monitor_id", monitor.ID, "err", err)
	}

	w.WriteHeader(http.StatusOK)
}

// monitorByToken reads the monitor a ping is for. An unknown token answers
// 404, the monitor having been deleted; any other failure answers 200, since
// a job must never fail, or stop pinging, because monitoring is down.
func (h *PingHandler) monitorByToken(w http.ResponseWriter, r *http.Request, token string) (db.CronMonitor, bool) {
	monitor, err := h.queries.GetCronMonitorByToken(r.Context(), token)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "not found", http.StatusNotFound)
		return monitor, false
	}
	if err != nil {
		slog.Default().Error("ping: read monitor", "err", err)
		w.WriteHeader(http.StatusOK)
		return monitor, false
	}
	return monitor, true
}

// sendStuckRunRecoveryAlert dispatches a recovery alert for a cron run that
// had previously crossed max_duration_mins and been flagged stuck (PRD zombie-job-detection).
// reason distinguishes whether it finally completed or was superseded by a
// new start ping — either way the stuck state is no longer current.
func (h *PingHandler) sendStuckRunRecoveryAlert(ctx context.Context, monitor db.CronMonitor, run db.CronRun, reason string) {
	if !monitor.AlertsEnabled {
		return
	}
	ranFor := worker.FormatDuration(time.Since(run.StartedAt.Time))
	n := worker.Notifiers{Queries: h.queries, Telegram: h.tg, Mailer: h.mailer, Webhook: h.wh, Slack: h.sl, SMS: h.sm, Logger: slog.Default()}
	worker.GoAlert(ctx, func(ctx context.Context) {
		worker.DispatchAlert(ctx, n, monitor.OrgID, worker.MonitorRef{Type: "cron", ID: monitor.ID}, worker.StuckRunRecoveryAlert(monitor.Name, reason, ranFor))
	})
}

// sendCronRecoveryAlert dispatches a recovery alert now that a
// previously-down cron monitor has checked in again and its incident is
// resolved, which happens regardless of AlertsEnabled — only the alert send
// itself is gated by that setting (matches the uptime-monitor worker's
// pattern). Routed through worker.DispatchAlert so cron recovery alerts
// respect the monitor's attached notification_channels, same as every other
// alert path.
func (h *PingHandler) sendCronRecoveryAlert(ctx context.Context, monitor db.CronMonitor, down time.Duration) {
	if !monitor.AlertsEnabled {
		return
	}
	downtime := worker.FormatDuration(down)
	n := worker.Notifiers{Queries: h.queries, Telegram: h.tg, Mailer: h.mailer, Webhook: h.wh, Slack: h.sl, SMS: h.sm, Logger: slog.Default()}
	worker.GoAlert(ctx, func(ctx context.Context) {
		worker.DispatchAlert(ctx, n, monitor.OrgID, worker.MonitorRef{Type: "cron", ID: monitor.ID}, worker.CronRecoveryAlert(monitor.Name, downtime))
	})
}

// buildPingMetadata captures the ping's query-string params (e.g. a CI job
// reporting ?build=142&state=success) as JSON, capped so one chatty caller
// can't bloat storage. Returns nil (no metadata column write) when the ping
// carries no query params. Never errors — an oversized or malformed param
// set is truncated, not rejected, since a ping must always succeed.
func buildPingMetadata(r *http.Request) []byte {
	query := r.URL.Query()
	if len(query) == 0 {
		return nil
	}

	meta := make(map[string]string, len(query))
	for key, values := range query {
		if len(meta) >= maxPingMetadataPairs {
			break
		}
		if len(key) > maxPingMetadataKeyLen {
			key = key[:maxPingMetadataKeyLen]
		}
		value := values[0]
		if len(value) > maxPingMetadataValueLen {
			value = value[:maxPingMetadataValueLen]
		}
		meta[key] = value
	}

	b, err := json.Marshal(meta)
	if err != nil {
		return nil
	}
	return b
}

// realIP extracts the client IP, respecting common proxy headers.
func realIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		if i := strings.IndexByte(fwd, ','); i >= 0 {
			return strings.TrimSpace(fwd[:i])
		}
		return strings.TrimSpace(fwd)
	}
	addr := r.RemoteAddr
	if i := strings.LastIndexByte(addr, ':'); i >= 0 {
		return addr[:i]
	}
	return addr
}

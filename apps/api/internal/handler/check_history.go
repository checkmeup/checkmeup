package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/respond"
)

// checkHistoryHours is how far back the dashboard's check strips reach: one
// tick per hour.
const checkHistoryHours = 48

type checkHistoryMonitor struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	// One entry per hour, oldest first, ending with the current hour:
	// "up" when every check that hour passed, "down" when any failed, null
	// when no check ran. A cron monitor is "up" every hour from its first
	// ping on that no incident was open (ListCronPingHistory). SSL and domain
	// monitors are checked once a day: every hour since they were created
	// takes the status their day had, "warn" when expiring soon (expiryTicks).
	Ticks []*string `json:"ticks"`
}

type checkHistoryResponse struct {
	Hours    int                   `json:"hours"`
	Monitors []checkHistoryMonitor `json:"monitors"`
}

// hourResult is one monitor's checks in one hour, whatever the monitor type.
type hourResult struct {
	monitorType string
	monitorID   uuid.UUID
	hour        time.Time
	checks      int32
	failures    int32
}

var (
	tickUp   = "up"
	tickWarn = "warn"
	tickDown = "down"
)

// buildCheckHistory turns sparse per-hour results into a dense tick list per
// monitor covering the `hours` hours that end with the one `now` falls in.
// Results outside that window are ignored; monitors with no results are
// left out.
func buildCheckHistory(now time.Time, hours int, results []hourResult) []checkHistoryMonitor {
	current := now.UTC().Truncate(time.Hour)
	start := current.Add(-time.Duration(hours-1) * time.Hour)

	type key struct {
		monitorType string
		id          uuid.UUID
	}
	byMonitor := map[key][]*string{}
	var order []key

	for _, res := range results {
		idx := int(res.hour.UTC().Truncate(time.Hour).Sub(start) / time.Hour)
		if idx < 0 || idx >= hours || res.checks+res.failures == 0 {
			continue
		}
		k := key{res.monitorType, res.monitorID}
		ticks, ok := byMonitor[k]
		if !ok {
			ticks = make([]*string, hours)
			order = append(order, k)
		}
		// A failure anywhere in the hour wins over passing checks, including
		// a cron incident row landing in the same hour as a ping.
		if res.failures > 0 {
			ticks[idx] = &tickDown
		} else if ticks[idx] == nil {
			ticks[idx] = &tickUp
		}
		byMonitor[k] = ticks
	}

	out := make([]checkHistoryMonitor, 0, len(order))
	for _, k := range order {
		out = append(out, checkHistoryMonitor{Type: k.monitorType, ID: k.id.String(), Ticks: byMonitor[k]})
	}
	return out
}

// ListCheckHistory returns the last 48 hours of check results for every
// uptime, port, DNS and cron monitor in the org. SSL and domain monitors keep
// no check history, so they never appear.
func (h *MonitorHandler) ListCheckHistory(w http.ResponseWriter, r *http.Request) {
	orgID, err := orgIDFrom(r)
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "authentication required", "unauthenticated")
		return
	}
	results, err := h.loadHourResults(r.Context(), orgID, int32(checkHistoryHours))
	if err != nil {
		slog.ErrorContext(r.Context(), "list check history failed", "err", err)
		respond.InternalError(w)
		return
	}
	now := time.Now()
	monitors := buildCheckHistory(now, checkHistoryHours, results)
	expiry, err := h.expiryHistory(r.Context(), orgID, now, checkHistoryHours)
	if err != nil {
		slog.ErrorContext(r.Context(), "list check history failed", "err", err)
		respond.InternalError(w)
		return
	}
	respond.JSON(w, http.StatusOK, checkHistoryResponse{
		Hours:    checkHistoryHours,
		Monitors: append(monitors, expiry...),
	})
}

// expiryHistory gives the org's SSL and domain monitors their strips from
// their status changes (PRD expiry-history).
func (h *MonitorHandler) expiryHistory(ctx context.Context, orgID uuid.UUID, now time.Time, hours int) ([]checkHistoryMonitor, error) {
	since := now.UTC().Truncate(time.Hour).Add(-time.Duration(hours-1) * time.Hour).Truncate(24 * time.Hour)
	var out []checkHistoryMonitor
	add := func(monitorType string, created map[uuid.UUID]time.Time, ids []uuid.UUID) error {
		changes, err := loadStatusChanges(ctx, h.queries, monitorType, ids, since)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if ticks := expiryTicks(now, hours, created[id], changes[id]); ticks != nil {
				out = append(out, checkHistoryMonitor{Type: monitorType, ID: id.String(), Ticks: ticks})
			}
		}
		return nil
	}
	ssl, err := h.queries.ListSSLMonitors(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("ssl: %w", err)
	}
	created := map[uuid.UUID]time.Time{}
	var ids []uuid.UUID
	for _, m := range ssl {
		created[m.ID] = m.CreatedAt.Time
		ids = append(ids, m.ID)
	}
	if err := add("ssl", created, ids); err != nil {
		return nil, err
	}
	domains, err := h.queries.ListDomainMonitors(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("domain: %w", err)
	}
	ids = nil
	for _, m := range domains {
		created[m.ID] = m.CreatedAt.Time
		ids = append(ids, m.ID)
	}
	if err := add("domain", created, ids); err != nil {
		return nil, err
	}
	return out, nil
}

// expiryTicks colors each hour since an SSL or domain monitor was created by
// the status its UTC day had (expiryDayStatuses): it is checked once a day,
// so a day has one status. nil, no strip, when no hour has one.
func expiryTicks(now time.Time, hours int, created time.Time, changes []statusChange) []*string {
	current := now.UTC().Truncate(time.Hour)
	start := current.Add(-time.Duration(hours-1) * time.Hour)
	firstDay := start.Truncate(24 * time.Hour)
	days := expiryDayStatuses(now, int(current.Truncate(24*time.Hour).Sub(firstDay)/(24*time.Hour))+1, changes)
	createdHour := created.UTC().Truncate(time.Hour)
	ticks := make([]*string, hours)
	colored := false
	for i := range ticks {
		hour := start.Add(time.Duration(i) * time.Hour)
		if hour.Before(createdHour) {
			continue
		}
		switch days[int(hour.Truncate(24*time.Hour).Sub(firstDay)/(24*time.Hour))] {
		case "up":
			ticks[i] = &tickUp
		case "expiring_soon":
			ticks[i] = &tickWarn
		case "expired", "error":
			ticks[i] = &tickDown
		}
		colored = colored || ticks[i] != nil
	}
	if !colored {
		return nil
	}
	return ticks
}

// loadHourResults collects the org's hourly check counts from every monitor
// type that keeps a check history. A cron incident hour counts as one failed
// check, since a missed ping leaves no row of its own.
func (h *MonitorHandler) loadHourResults(ctx context.Context, orgID uuid.UUID, hours int32) ([]hourResult, error) {
	var results []hourResult

	uptime, err := h.queries.ListUptimeCheckHistory(ctx, db.ListUptimeCheckHistoryParams{OrgID: orgID, Hours: hours})
	if err != nil {
		return nil, fmt.Errorf("uptime: %w", err)
	}
	for _, row := range uptime {
		results = append(results, hourResult{"uptime", row.MonitorID, row.Hour.Time, row.Checks, row.Failures})
	}

	port, err := h.queries.ListPortCheckHistory(ctx, db.ListPortCheckHistoryParams{OrgID: orgID, Hours: hours})
	if err != nil {
		return nil, fmt.Errorf("port: %w", err)
	}
	for _, row := range port {
		results = append(results, hourResult{"port", row.MonitorID, row.Hour.Time, row.Checks, row.Failures})
	}

	dns, err := h.queries.ListDNSCheckHistory(ctx, db.ListDNSCheckHistoryParams{OrgID: orgID, Hours: hours})
	if err != nil {
		return nil, fmt.Errorf("dns: %w", err)
	}
	for _, row := range dns {
		results = append(results, hourResult{"dns", row.MonitorID, row.Hour.Time, row.Checks, row.Failures})
	}

	pings, err := h.queries.ListCronPingHistory(ctx, db.ListCronPingHistoryParams{OrgID: orgID, Hours: hours})
	if err != nil {
		return nil, fmt.Errorf("cron pings: %w", err)
	}
	for _, row := range pings {
		results = append(results, hourResult{"cron", row.MonitorID, row.Hour.Time, row.Checks, row.Failures})
	}

	incidentHours, err := h.queries.ListCronIncidentHours(ctx, db.ListCronIncidentHoursParams{OrgID: orgID, Hours: hours})
	if err != nil {
		return nil, fmt.Errorf("cron incidents: %w", err)
	}
	for _, row := range incidentHours {
		results = append(results, hourResult{"cron", row.MonitorID, row.Hour.Time, 0, 1})
	}
	return results, nil
}

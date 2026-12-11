package handler

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/checkmeup/checkmeup/internal/db"
)

// statusChange is one change of an SSL or domain monitor's status, as the
// ssl_status_changes and domain_status_changes tables record them (PRD
// expiry-history).
type statusChange struct {
	at     time.Time
	status string
}

// expiryStatusRank orders statuses from no data up to the worst. Paused and
// waiting rank with no data: nothing was checked.
var expiryStatusRank = map[string]int{
	"up":            1,
	"expiring_soon": 2,
	"expired":       3,
	"error":         3,
}

// expiryDayStatuses gives, for each of the `days` UTC days that end with
// now's, the worst status the monitor had that day (expiryStatuses).
func expiryDayStatuses(now time.Time, days int, changes []statusChange) []string {
	today := now.UTC().Truncate(24 * time.Hour)
	return expiryStatuses(today.AddDate(0, 0, 1-days), 24*time.Hour, days, changes)
}

// expiryStatuses gives, for each of n periods of length step from start, the
// worst status the monitor had in it: the one holding at its start, carried
// from the last change before it, and any it changed to during it. "" when
// it had none but paused or waiting, or when nothing had been recorded yet.
// changes must be oldest first.
func expiryStatuses(start time.Time, step time.Duration, n int, changes []statusChange) []string {
	out := make([]string, n)
	holding, next := "", 0
	for i := range out {
		from := start.Add(time.Duration(i) * step)
		to := from.Add(step)
		for next < len(changes) && changes[next].at.Before(from) {
			holding = changes[next].status
			next++
		}
		worst := holding
		for next < len(changes) && changes[next].at.Before(to) {
			holding = changes[next].status
			if expiryStatusRank[holding] > expiryStatusRank[worst] {
				worst = holding
			}
			next++
		}
		if expiryStatusRank[worst] > 0 {
			out[i] = worst
		}
	}
	return out
}

// loadStatusChanges returns the status changes of SSL or domain monitors
// (monitorType "ssl" or "domain") that expiryDayStatuses needs for the days
// from since on, by monitor, oldest first.
func loadStatusChanges(ctx context.Context, q *db.Queries, monitorType string, ids []uuid.UUID, since time.Time) (map[uuid.UUID][]statusChange, error) {
	out := map[uuid.UUID][]statusChange{}
	add := func(id uuid.UUID, at pgtype.Timestamptz, status string) {
		out[id] = append(out[id], statusChange{at: at.Time, status: status})
	}
	sinceTS := pgtype.Timestamptz{Time: since, Valid: true}
	switch monitorType {
	case "ssl":
		rows, err := q.ListSSLStatusChanges(ctx, db.ListSSLStatusChangesParams{MonitorIds: ids, Since: sinceTS})
		if err != nil {
			return nil, fmt.Errorf("list ssl status changes: %w", err)
		}
		for _, r := range rows {
			add(r.MonitorID, r.ChangedAt, r.Status)
		}
	case "domain":
		rows, err := q.ListDomainStatusChanges(ctx, db.ListDomainStatusChangesParams{MonitorIds: ids, Since: sinceTS})
		if err != nil {
			return nil, fmt.Errorf("list domain status changes: %w", err)
		}
		for _, r := range rows {
			add(r.MonitorID, r.ChangedAt, r.Status)
		}
	}
	return out, nil
}

package worker

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/db"
)

// PRD expiry-history: the daily check runs once each UTC day at the time of
// day the monitor was created, not 24 hours after the last check finished,
// which drifts later each day and now and then skips a day.
func TestExpiryDailyCheck_AnchoredToCreationTimeOfDay(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	org := testOrg(t, queries, pool)
	created := time.Date(2026, 1, 5, 5, 17, 0, 0, time.UTC)
	now := time.Now().UTC()
	want := time.Date(now.Year(), now.Month(), now.Day()+1, 5, 17, 0, 0, time.UTC)

	t.Run("ssl", func(t *testing.T) {
		m := testSSLMonitor(t, queries, org.ID, "example.com")
		mustExecWorker(t, pool, "UPDATE ssl_monitors SET created_at = $2 WHERE id = $1", m.ID, created)
		got, err := queries.UpdateSSLMonitorCheck(context.Background(), db.UpdateSSLMonitorCheckParams{ID: m.ID, Status: db.SslMonitorStatusUp})
		if err != nil {
			t.Fatalf("update check: %v", err)
		}
		if !got.NextCheckAt.Time.Equal(want) {
			t.Fatalf("next check = %v, want %v", got.NextCheckAt.Time.UTC(), want)
		}
	})
	t.Run("domain", func(t *testing.T) {
		m := testDomainMonitor(t, queries, org.ID, "example.com")
		mustExecWorker(t, pool, "UPDATE domain_monitors SET created_at = $2 WHERE id = $1", m.ID, created)
		got, err := queries.UpdateDomainMonitorCheck(context.Background(), db.UpdateDomainMonitorCheckParams{ID: m.ID, Status: db.DomainMonitorStatusUp})
		if err != nil {
			t.Fatalf("update check: %v", err)
		}
		if !got.NextCheckAt.Time.Equal(want) {
			t.Fatalf("next check = %v, want %v", got.NextCheckAt.Time.UTC(), want)
		}
	})
}

// PRD expiry-history: changes older than 90 days are pruned, but a monitor's
// last change before then still holds on the first days of its bar, so it is
// kept.
func TestPruneOldStatusChanges(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	org := testOrg(t, queries, pool)

	for _, table := range []string{"ssl", "domain"} {
		t.Run(table, func(t *testing.T) {
			var id pgtype.UUID
			var stable pgtype.UUID
			if table == "ssl" {
				id = pgtype.UUID{Bytes: testSSLMonitor(t, queries, org.ID, "a.example.com").ID, Valid: true}
				stable = pgtype.UUID{Bytes: testSSLMonitor(t, queries, org.ID, "b.example.com").ID, Valid: true}
			} else {
				id = pgtype.UUID{Bytes: testDomainMonitor(t, queries, org.ID, "a.example.com").ID, Valid: true}
				stable = pgtype.UUID{Bytes: testDomainMonitor(t, queries, org.ID, "b.example.com").ID, Valid: true}
			}
			changes := table + "_status_changes"
			mustExecWorker(t, pool, "DELETE FROM "+changes+" WHERE monitor_id IN ($1, $2)", id, stable)
			for _, days := range []int{120, 100, 50} {
				mustExecWorker(t, pool, "INSERT INTO "+changes+" (monitor_id, changed_at, status) VALUES ($1, NOW() - make_interval(days => $2), 'up')", id, days)
			}
			mustExecWorker(t, pool, "INSERT INTO "+changes+" (monitor_id, changed_at, status) VALUES ($1, NOW() - INTERVAL '200 days', 'up')", stable)

			pruneOldPings(context.Background(), queries, testLogger())

			if got := statusChangeAges(t, pool, changes, id); len(got) != 2 || got[0] != 100 || got[1] != 50 {
				t.Fatalf("want the changes 100 and 50 days old kept, got %v", got)
			}
			if got := statusChangeAges(t, pool, changes, stable); len(got) != 1 || got[0] != 200 {
				t.Fatalf("want a stable monitor's only change kept, got %v", got)
			}
		})
	}
}

// statusChangeAges lists a monitor's status changes by age in whole days,
// oldest first.
func statusChangeAges(t *testing.T, pool *pgxpool.Pool, table string, id pgtype.UUID) []int {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		"SELECT EXTRACT(DAY FROM NOW() - changed_at)::int FROM "+table+" WHERE monitor_id = $1 ORDER BY changed_at", id)
	if err != nil {
		t.Fatalf("query status changes: %v", err)
	}
	ages, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		t.Fatalf("scan status changes: %v", err)
	}
	return ages
}

package worker

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/db"
)

// A check is due again one interval after it was due, not after it
// finished: the 30-second tick and the check's own time used to add up to
// 30 seconds to every interval (5 minutes ran as 5.5 in production on
// 2026-12-11). A check that ran far behind its time, after the worker was
// down, is due one interval after it ran instead, so it doesn't run again at
// once.
func TestCheckDueOneIntervalAfterItWasDue(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	org := testOrg(t, queries, pool)
	ctx := context.Background()

	monitors := []struct {
		table  string
		create func() uuid.UUID
		record map[string]func(uuid.UUID) error
	}{
		{"uptime_monitors", func() uuid.UUID { return testUptimeMonitor(t, queries, org.ID, "https://example.com").ID },
			map[string]func(uuid.UUID) error{
				"up":      func(id uuid.UUID) error { _, err := queries.RecordUptimeCheckUp(ctx, id); return err },
				"failure": func(id uuid.UUID) error { _, err := queries.RecordUptimeCheckFailure(ctx, id); return err },
			}},
		{"port_monitors", func() uuid.UUID {
			return testPortMonitor(t, queries, org.ID, "example.com", 443, db.PortExpectedStateOpen).ID
		},
			map[string]func(uuid.UUID) error{
				"up":      func(id uuid.UUID) error { _, err := queries.RecordPortCheckUp(ctx, id); return err },
				"failure": func(id uuid.UUID) error { _, err := queries.RecordPortCheckFailure(ctx, id); return err },
			}},
		{"dns_monitors", func() uuid.UUID {
			m, err := queries.CreateDNSMonitor(ctx, db.CreateDNSMonitorParams{
				OrgID: org.ID, Name: "DNS", Hostname: "example.com", RecordType: db.DnsRecordTypeA, IntervalMins: 5,
			})
			if err != nil {
				t.Fatalf("create dns monitor: %v", err)
			}
			return m.ID
		},
			map[string]func(uuid.UUID) error{
				"up": func(id uuid.UUID) error {
					_, err := queries.RecordDNSCheckUp(ctx, db.RecordDNSCheckUpParams{ID: id})
					return err
				},
				"failure": func(id uuid.UUID) error {
					_, err := queries.RecordDNSCheckFailure(ctx, db.RecordDNSCheckFailureParams{ID: id})
					return err
				},
			}},
	}
	for _, m := range monitors {
		for outcome, record := range m.record {
			t.Run(m.table+"/"+outcome, func(t *testing.T) {
				id := m.create()
				due := time.Now().Add(-20 * time.Second).UTC().Truncate(time.Microsecond)
				mustExecWorker(t, pool, "UPDATE "+m.table+" SET interval_mins = 5, next_check_at = $2 WHERE id = $1", id, due)
				if err := record(id); err != nil {
					t.Fatalf("record check: %v", err)
				}
				if got := nextCheckAt(t, pool, m.table, id); !got.Equal(due.Add(5 * time.Minute)) {
					t.Fatalf("next check = %v, want 5 minutes after it was due, %v", got, due.Add(5*time.Minute))
				}

				mustExecWorker(t, pool, "UPDATE "+m.table+" SET next_check_at = NOW() - INTERVAL '1 hour' WHERE id = $1", id)
				before := time.Now()
				if err := record(id); err != nil {
					t.Fatalf("record check: %v", err)
				}
				if got := nextCheckAt(t, pool, m.table, id); got.Before(before.Add(5*time.Minute - time.Second)) {
					t.Fatalf("an hour behind: next check = %v, want about 5 minutes from now", got)
				}
			})
		}
	}
}

func nextCheckAt(t *testing.T, pool *pgxpool.Pool, table string, id uuid.UUID) time.Time {
	t.Helper()
	var next time.Time
	if err := pool.QueryRow(context.Background(), "SELECT next_check_at FROM "+table+" WHERE id = $1", id).Scan(&next); err != nil {
		t.Fatalf("read next check: %v", err)
	}
	return next.UTC()
}

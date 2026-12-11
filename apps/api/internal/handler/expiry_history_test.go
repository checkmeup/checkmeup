package handler

import (
	"context"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestExpiryDayStatuses(t *testing.T) {
	now := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	day := func(daysAgo int, hour int) time.Time {
		return time.Date(2026, 12, 11-daysAgo, hour, 0, 0, 0, time.UTC)
	}
	cases := []struct {
		name    string
		changes []statusChange
		want    []string // the last 6 days, today last
	}{
		{
			name:    "no changes: no data",
			changes: nil,
			want:    []string{"", "", "", "", "", ""},
		},
		{
			name:    "a status holds from its change until the next, and the days before have no data",
			changes: []statusChange{{day(3, 10), "waiting"}, {day(3, 10), "up"}},
			want:    []string{"", "", "up", "up", "up", "up"},
		},
		{
			name: "a failure only colors the day it happened",
			changes: []statusChange{
				{day(5, 9), "up"}, {day(2, 9), "error"}, {day(2, 11), "up"},
			},
			want: []string{"up", "up", "up", "error", "up", "up"},
		},
		{
			name: "a failure late in the day colors that day, and lasts until the next change",
			changes: []statusChange{
				{day(5, 9), "up"}, {day(3, 23), "error"}, {day(1, 9), "up"},
			},
			want: []string{"up", "up", "error", "error", "error", "up"},
		},
		{
			name: "expiring soon gives way to a failure the same day",
			changes: []statusChange{
				{day(5, 9), "expiring_soon"}, {day(0, 9), "expired"},
			},
			want: []string{"expiring_soon", "expiring_soon", "expiring_soon", "expiring_soon", "expiring_soon", "expired"},
		},
		{
			name: "a day paused from start to end has no data; one paused for part of it keeps its status",
			changes: []statusChange{
				{day(5, 9), "up"}, {day(4, 12), "paused"}, {day(1, 8), "waiting"}, {day(1, 8), "up"},
			},
			want: []string{"up", "up", "", "", "up", "up"},
		},
		{
			name: "a change before the days shown carries into them",
			changes: []statusChange{
				{day(40, 9), "up"},
			},
			want: []string{"up", "up", "up", "up", "up", "up"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := expiryDayStatuses(now, 6, tc.changes); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// PRD expiry-history: every change of an SSL or domain monitor's status is
// kept, whichever path made it, and a write that leaves it as it was adds
// nothing.
func TestStatusChangesRecordEveryChange(t *testing.T) {
	authH, monitorH, pool := testMonitorHandler(t)
	u := signUpTestUser(t, authH, pool)
	statuses := func(table, id string) []string {
		t.Helper()
		rows, err := pool.Query(context.Background(), "SELECT status::text FROM "+table+" WHERE monitor_id = $1 ORDER BY changed_at", id)
		if err != nil {
			t.Fatalf("query %s: %v", table, err)
		}
		got, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatalf("scan %s: %v", table, err)
		}
		return got
	}

	for _, kind := range []string{"ssl", "domain"} {
		t.Run(kind, func(t *testing.T) {
			var ref monitorRef
			pause, resume := monitorH.PauseSSLMonitor, monitorH.ResumeSSLMonitor
			if kind == "ssl" {
				ref = createSSLMonitor(t, monitorH, u.access, "Cert")
			} else {
				ref = createDomainMonitor(t, monitorH, u.access, "Domain")
				pause, resume = monitorH.PauseDomainMonitor, monitorH.ResumeDomainMonitor
			}
			mustExec(t, pool, "UPDATE "+kind+"_monitors SET status = 'up' WHERE id = $1", ref.ID)
			mustExec(t, pool, "UPDATE "+kind+"_monitors SET status = 'up', updated_at = NOW() WHERE id = $1", ref.ID)
			for _, h := range []http.HandlerFunc{pause, resume} {
				if w := doSSLMonitorRequest(t, http.MethodPost, h, u.access, ref.ID, nil); w.Code != http.StatusOK {
					t.Fatalf("pause/resume: want 200, got %d: %s", w.Code, w.Body.String())
				}
			}

			got := statuses(kind+"_status_changes", ref.ID)
			if want := []string{"waiting", "up", "paused", "waiting"}; !reflect.DeepEqual(got, want) {
				t.Fatalf("changes = %q, want %q", got, want)
			}
		})
	}
}

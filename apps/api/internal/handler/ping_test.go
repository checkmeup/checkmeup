package handler

// Tests for ping.go: the public, unauthenticated GET /ping/{token} endpoint
// cron jobs hit to check in, plus its pure helper functions. Integration
// tests follow the same conventions as the other *_test.go files in this
// package (real Postgres, ADR testing); the pure function realIP is
// tested with exact-value table tests. NextPing moved to worker, which
// counts a cron monitor's missed runs from it. Downtime formatting
// (formerly a local formatDuration here) moved to worker.FormatDuration —
// see worker_test.go — once the cron-recovery path started sharing
// worker.DispatchAlert instead of sending alerts directly (PRD webhook-alerts).

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/config"
	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/email"
	"github.com/checkmeup/checkmeup/internal/slack"
	"github.com/checkmeup/checkmeup/internal/telegram"
	"github.com/checkmeup/checkmeup/internal/twilio"
	"github.com/checkmeup/checkmeup/internal/webhook"
	"github.com/checkmeup/checkmeup/internal/worker"
)

func testPingHandler(t *testing.T) (*AuthHandler, *MonitorHandler, *PingHandler, *pgxpool.Pool) {
	t.Helper()
	pool := testPool(t)
	cfg := &config.Config{
		Env:           "development",
		JWTSecret:     testJWTSecret,
		JWTAccessTTL:  15 * time.Minute,
		JWTRefreshTTL: 7 * 24 * time.Hour,
		AppURL:        "http://localhost:5173",
		BaseURL:       "http://localhost:8080",
	}
	authH := NewAuthHandler(cfg, pool)
	monitorH := NewMonitorHandler(cfg, pool, telegram.NewClient(""))
	// The recovery-webhook subtest in TestReceivePing POSTs to a local
	// httptest server, which webhook.NewClient's SSRF protections (loopback
	// blocked) would refuse to dial — not exercised here, see webhook_test.go.
	wh := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
	pingH := NewPingHandler(pool, telegram.NewClient(""), email.NewSender(""), wh, slack.NewClient(), twilio.NewClient("", "", "", "", ""))
	return authH, monitorH, pingH, pool
}

func doPing(t *testing.T, h *PingHandler, token string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/ping/"+token, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req = withURLParam(req, "token", token)
	w := httptest.NewRecorder()
	h.ReceivePing(w, req)
	// A recovery alert goes out after the response; wait for it.
	worker.WaitForAlerts()
	return w
}

func TestReceivePing(t *testing.T) {
	authH, monitorH, pingH, pool := testPingHandler(t)

	t.Run("unknown token returns 404", func(t *testing.T) {
		w := doPing(t, pingH, "no-such-token", nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("want 404, got %d", w.Code)
		}
	})

	t.Run("success records a ping and flips status to up", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Pinged job")
		token := cronPingToken(t, pool, mon.ID)

		w := doPing(t, pingH, token, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}

		row := getCronMonitorRow(t, pool, mon.ID)
		if row.Status != db.MonitorStatusUp {
			t.Fatalf("want status up, got %q", row.Status)
		}
		if !row.LastPingAt.Valid {
			t.Fatal("want last_ping_at set")
		}
		if !row.NextPingAt.Valid {
			t.Fatal("want next_ping_at set")
		}

		var pingCount int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM cron_pings WHERE monitor_id = $1", mon.ID).Scan(&pingCount); err != nil {
			t.Fatalf("count pings: %v", err)
		}
		if pingCount != 1 {
			t.Fatalf("want 1 ping recorded, got %d", pingCount)
		}
	})

	t.Run("source IP resolution", func(t *testing.T) {
		cases := []struct {
			name    string
			headers map[string]string
			want    string
		}{
			{"falls back to RemoteAddr", nil, "192.0.2.1"},
			{"X-Real-IP wins", map[string]string{"X-Real-IP": "203.0.113.5"}, "203.0.113.5"},
			{"X-Forwarded-For takes the first hop", map[string]string{"X-Forwarded-For": "203.0.113.9, 10.0.0.1"}, "203.0.113.9"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				u := signUpTestUser(t, authH, pool)
				mon := createCronMonitor(t, monitorH, u.access, "IP test job")
				token := cronPingToken(t, pool, mon.ID)

				w := doPing(t, pingH, token, tc.headers)
				if w.Code != http.StatusOK {
					t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
				}

				var sourceIP string
				if err := pool.QueryRow(context.Background(),
					"SELECT source_ip FROM cron_pings WHERE monitor_id = $1", mon.ID,
				).Scan(&sourceIP); err != nil {
					t.Fatalf("query source_ip: %v", err)
				}
				if sourceIP != tc.want {
					t.Fatalf("want source IP %q, got %q", tc.want, sourceIP)
				}
			})
		}
	})

	t.Run("a paused monitor is not flipped to up or rescheduled", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Paused job")
		pauseW := doMonitorRequest(t, http.MethodPost, monitorH.PauseCronMonitor, u.access, mon.ID, nil)
		if pauseW.Code != http.StatusOK {
			t.Fatalf("setup: pause want 200, got %d", pauseW.Code)
		}

		token := cronPingToken(t, pool, mon.ID)
		w := doPing(t, pingH, token, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}

		row := getCronMonitorRow(t, pool, mon.ID)
		if row.Status != db.MonitorStatusPaused {
			t.Fatalf("want status to remain paused, got %q", row.Status)
		}
		if row.LastPingAt.Valid {
			t.Fatal("want last_ping_at to remain unset while paused")
		}

		var pingCount int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM cron_pings WHERE monitor_id = $1", mon.ID).Scan(&pingCount); err != nil {
			t.Fatalf("count pings: %v", err)
		}
		if pingCount != 1 {
			t.Fatalf("want the ping itself still recorded even while paused, got %d", pingCount)
		}
	})

	t.Run("recovery resolves the open incident when alerts are enabled", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Recovering job")
		seedCronDown(t, pool, mon.ID, time.Now().Add(-30*time.Minute))
		token := cronPingToken(t, pool, mon.ID)

		w := doPing(t, pingH, token, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}

		row := getCronMonitorRow(t, pool, mon.ID)
		if row.Status != db.MonitorStatusUp {
			t.Fatalf("want status up after recovery ping, got %q", row.Status)
		}

		var resolved bool
		if err := pool.QueryRow(context.Background(),
			"SELECT resolved_at IS NOT NULL FROM cron_incidents WHERE monitor_id = $1", mon.ID,
		).Scan(&resolved); err != nil {
			t.Fatalf("query incident: %v", err)
		}
		if !resolved {
			t.Fatal("want the open incident resolved on recovery")
		}
	})

	t.Run("answers the ping while the recovery alert's webhook is still sending", func(t *testing.T) {
		release := make(chan struct{})
		releaseHook := sync.OnceFunc(func() { close(release) })
		received := make(chan webhook.Event, 1)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var e webhook.Event
			_ = json.NewDecoder(r.Body).Decode(&e)
			<-release
			received <- e
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()
		defer releaseHook()

		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Recovering job, slow webhook")
		seedCronDown(t, pool, mon.ID, time.Now().Add(-30*time.Minute))
		queries := db.New(pool)
		channel, err := queries.CreateNotificationChannel(context.Background(), db.CreateNotificationChannelParams{
			OrgID: uuid.MustParse(u.resp.OrgID), Type: db.NotificationChannelTypeWebhook, Name: "Slow hook",
			Config: []byte(`{"url":"` + srv.URL + `","secret":"shh"}`),
		})
		if err != nil {
			t.Fatalf("create webhook channel: %v", err)
		}
		if err := queries.InsertMonitorNotificationChannel(context.Background(), db.InsertMonitorNotificationChannelParams{
			ChannelID: channel.ID, MonitorType: "cron", MonitorID: uuid.MustParse(mon.ID),
		}); err != nil {
			t.Fatalf("attach webhook channel: %v", err)
		}

		// A cron job that gives up on its ping cancels the request's context.
		ctx, hangUp := context.WithCancel(context.Background())
		token := cronPingToken(t, pool, mon.ID)
		req := withURLParam(httptest.NewRequest(http.MethodGet, "/ping/"+token, nil).WithContext(ctx), "token", token)
		w := httptest.NewRecorder()
		done := make(chan struct{})
		go func() {
			pingH.ReceivePing(w, req)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("the ping waited for the webhook to answer")
		}
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}

		hangUp()
		releaseHook()
		worker.WaitForAlerts()
		select {
		case e := <-received:
			if e.EventType != "recovery" {
				t.Fatalf("want a recovery event, got %+v", e)
			}
		default:
			t.Fatal("the recovery alert was lost when the pinging job hung up")
		}
	})

	t.Run("recovery delivers a webhook event via the monitor's attached channel", func(t *testing.T) {
		var gotEvent webhook.Event
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotEvent)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Recovering job, webhook")
		seedCronDown(t, pool, mon.ID, time.Now().Add(-30*time.Minute))

		orgID, err := uuid.Parse(u.resp.OrgID)
		if err != nil {
			t.Fatalf("parse org id: %v", err)
		}
		monID, err := uuid.Parse(mon.ID)
		if err != nil {
			t.Fatalf("parse monitor id: %v", err)
		}

		queries := db.New(pool)
		channel, err := queries.CreateNotificationChannel(context.Background(), db.CreateNotificationChannelParams{
			OrgID: orgID, Type: db.NotificationChannelTypeWebhook, Name: "Hook",
			Config: []byte(`{"url":"` + srv.URL + `","secret":"shh"}`),
		})
		if err != nil {
			t.Fatalf("create webhook channel: %v", err)
		}
		if err := queries.InsertMonitorNotificationChannel(context.Background(), db.InsertMonitorNotificationChannelParams{
			ChannelID: channel.ID, MonitorType: "cron", MonitorID: monID,
		}); err != nil {
			t.Fatalf("attach webhook channel: %v", err)
		}

		token := cronPingToken(t, pool, mon.ID)
		w := doPing(t, pingH, token, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}

		if gotEvent.EventType != "recovery" {
			t.Fatalf("want a recovery webhook event, got %+v", gotEvent)
		}
		if gotEvent.DowntimeDuration == "" {
			t.Fatal("want a non-empty downtime duration on the recovery event")
		}
	})

	t.Run("recovery resolves the incident even with alerts disabled", func(t *testing.T) {
		// Incident resolution must not depend on AlertsEnabled — only the
		// alert send itself is gated by that setting (matches the
		// uptime-monitor worker's pattern). Otherwise a monitor with alerts
		// off would accumulate permanently-open incidents on every down cycle.
		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Recovering job, alerts off")
		seedCronDown(t, pool, mon.ID, time.Now().Add(-30*time.Minute))
		if _, err := pool.Exec(context.Background(), "UPDATE cron_monitors SET alerts_enabled = false WHERE id = $1", mon.ID); err != nil {
			t.Fatalf("disable alerts: %v", err)
		}
		token := cronPingToken(t, pool, mon.ID)

		w := doPing(t, pingH, token, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}

		row := getCronMonitorRow(t, pool, mon.ID)
		if row.Status != db.MonitorStatusUp {
			t.Fatalf("want status up after recovery ping, got %q", row.Status)
		}

		var resolved bool
		if err := pool.QueryRow(context.Background(),
			"SELECT resolved_at IS NOT NULL FROM cron_incidents WHERE monitor_id = $1", mon.ID,
		).Scan(&resolved); err != nil {
			t.Fatalf("query incident: %v", err)
		}
		if !resolved {
			t.Fatal("want the open incident resolved on recovery even with alerts disabled")
		}
	})

	t.Run("a ping whose history row fails to write still recovers the monitor", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Recovering job, history fails")
		seedCronDown(t, pool, mon.ID, time.Now().Add(-30*time.Minute))
		token := cronPingToken(t, pool, mon.ID)

		name := "fail_ping_" + strings.ReplaceAll(mon.ID, "-", "")
		mustExec(t, pool, fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.monitor_id = '%s' THEN RAISE EXCEPTION 'injected failure'; END IF;
  RETURN NEW;
END $$`, name, mon.ID))
		mustExec(t, pool, fmt.Sprintf("CREATE TRIGGER %s BEFORE INSERT ON cron_pings FOR EACH ROW EXECUTE FUNCTION %s()", name, name))
		t.Cleanup(func() {
			mustExec(t, pool, fmt.Sprintf("DROP TRIGGER %s ON cron_pings", name))
			mustExec(t, pool, fmt.Sprintf("DROP FUNCTION %s()", name))
		})

		if w := doPing(t, pingH, token, nil); w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d", w.Code)
		}
		if row := getCronMonitorRow(t, pool, mon.ID); row.Status != db.MonitorStatusUp {
			t.Fatalf("want the monitor up although its ping history failed to write, got %q", row.Status)
		}
	})

	t.Run("a ping that can't read its monitor answers 200, not 404", func(t *testing.T) {
		closed := testPool(t)
		closed.Close() // a closed pool fails every query, as a dropped connection would
		h := NewPingHandler(closed, telegram.NewClient(""), email.NewSender(""), webhook.NewClient(), slack.NewClient(), twilio.NewClient("", "", "", "", ""))
		if w := doPing(t, h, "any-token", nil); w.Code != http.StatusOK {
			t.Fatalf("want 200 when the database fails, got %d", w.Code)
		}
	})

	t.Run("a ping whose incident fails to resolve leaves the monitor down for the next ping", func(t *testing.T) {
		// Up with its incident still open would never resolve it (PRD alert-delivery).
		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Recovering job, resolve fails")
		seedCronDown(t, pool, mon.ID, time.Now().Add(-30*time.Minute))
		token := cronPingToken(t, pool, mon.ID)

		name := "fail_resolve_" + strings.ReplaceAll(mon.ID, "-", "")
		mustExec(t, pool, fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.monitor_id = '%s' THEN RAISE EXCEPTION 'injected failure'; END IF;
  RETURN NEW;
END $$`, name, mon.ID))
		mustExec(t, pool, fmt.Sprintf("CREATE TRIGGER %s BEFORE UPDATE ON cron_incidents FOR EACH ROW EXECUTE FUNCTION %s()", name, name))
		lifted := false
		lift := func() {
			if !lifted {
				lifted = true
				mustExec(t, pool, fmt.Sprintf("DROP TRIGGER %s ON cron_incidents", name))
				mustExec(t, pool, fmt.Sprintf("DROP FUNCTION %s()", name))
			}
		}
		t.Cleanup(lift)

		if w := doPing(t, pingH, token, nil); w.Code != http.StatusOK {
			t.Fatalf("want 200 even when the resolve fails, got %d", w.Code)
		}
		if row := getCronMonitorRow(t, pool, mon.ID); row.Status != db.MonitorStatusDown {
			t.Fatalf("want the monitor still down when its incident failed to resolve, got %q", row.Status)
		}

		lift()
		doPing(t, pingH, token, nil)
		if row := getCronMonitorRow(t, pool, mon.ID); row.Status != db.MonitorStatusUp {
			t.Fatalf("want status up after the next ping, got %q", row.Status)
		}
		var open int
		if err := pool.QueryRow(context.Background(),
			"SELECT COUNT(*) FROM cron_incidents WHERE monitor_id = $1 AND resolved_at IS NULL", mon.ID,
		).Scan(&open); err != nil {
			t.Fatalf("query incidents: %v", err)
		}
		if open != 0 {
			t.Fatalf("want the incident resolved by the next ping, %d open", open)
		}
	})

	t.Run("a ping that fails to mark the monitor up leaves its incident open for the next ping", func(t *testing.T) {
		// Resolving the incident while the monitor stays down would leave it
		// down with no incident: the worker skips down monitors, so the job
		// failing again would alert nobody.
		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Recovering job, update fails")
		seedCronDown(t, pool, mon.ID, time.Now().Add(-30*time.Minute))
		token := cronPingToken(t, pool, mon.ID)

		// Makes every update of this monitor fail, as a dropped connection would.
		name := "fail_update_" + strings.ReplaceAll(mon.ID, "-", "")
		mustExec(t, pool, fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.id = '%s' THEN RAISE EXCEPTION 'injected failure'; END IF;
  RETURN NEW;
END $$`, name, mon.ID))
		mustExec(t, pool, fmt.Sprintf("CREATE TRIGGER %s BEFORE UPDATE ON cron_monitors FOR EACH ROW EXECUTE FUNCTION %s()", name, name))
		lifted := false
		lift := func() {
			if !lifted {
				lifted = true
				mustExec(t, pool, fmt.Sprintf("DROP TRIGGER %s ON cron_monitors", name))
				mustExec(t, pool, fmt.Sprintf("DROP FUNCTION %s()", name))
			}
		}
		t.Cleanup(lift)

		if w := doPing(t, pingH, token, nil); w.Code != http.StatusOK {
			t.Fatalf("want 200 even when the update fails, got %d", w.Code)
		}
		incidentResolved := func() bool {
			t.Helper()
			var resolved bool
			if err := pool.QueryRow(context.Background(),
				"SELECT resolved_at IS NOT NULL FROM cron_incidents WHERE monitor_id = $1", mon.ID,
			).Scan(&resolved); err != nil {
				t.Fatalf("query incident: %v", err)
			}
			return resolved
		}
		if incidentResolved() {
			t.Fatal("want the incident left open while the monitor is still down")
		}

		lift()
		doPing(t, pingH, token, nil)
		if row := getCronMonitorRow(t, pool, mon.ID); row.Status != db.MonitorStatusUp {
			t.Fatalf("want status up after the next ping, got %q", row.Status)
		}
		if !incidentResolved() {
			t.Fatal("want the incident resolved by the next ping")
		}
	})
}

func doPingStart(t *testing.T, h *PingHandler, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/ping/"+token+"/start", nil)
	req = withURLParam(req, "token", token)
	w := httptest.NewRecorder()
	h.ReceivePingStart(w, req)
	// A recovery alert goes out after the response; wait for it.
	worker.WaitForAlerts()
	return w
}

// seedCronRun inserts a cron_runs row directly, simulating a run the worker
// has already flagged stuck (alerted=true) without needing a real 30s tick.
func seedCronRun(t *testing.T, pool *pgxpool.Pool, monitorID string, startedAt time.Time, alerted bool) {
	t.Helper()
	var alertedAt any
	if alerted {
		alertedAt = time.Now()
	}
	if _, err := pool.Exec(context.Background(),
		"INSERT INTO cron_runs (monitor_id, started_at, alerted_at) VALUES ($1, $2, $3)",
		monitorID, startedAt, alertedAt,
	); err != nil {
		t.Fatalf("seed cron run: %v", err)
	}
}

// attachWebhookChannel creates a webhook notification channel pointed at url
// and attaches it to the given cron monitor, so a test can assert on the
// dispatched alert's content.
func attachWebhookChannel(t *testing.T, pool *pgxpool.Pool, u signedUpUser, monitorID, url string) {
	t.Helper()
	orgID, err := uuid.Parse(u.resp.OrgID)
	if err != nil {
		t.Fatalf("parse org id: %v", err)
	}
	monID, err := uuid.Parse(monitorID)
	if err != nil {
		t.Fatalf("parse monitor id: %v", err)
	}
	queries := db.New(pool)
	channel, err := queries.CreateNotificationChannel(context.Background(), db.CreateNotificationChannelParams{
		OrgID: orgID, Type: db.NotificationChannelTypeWebhook, Name: "Hook",
		Config: []byte(`{"url":"` + url + `","secret":"shh"}`),
	})
	if err != nil {
		t.Fatalf("create webhook channel: %v", err)
	}
	if err := queries.InsertMonitorNotificationChannel(context.Background(), db.InsertMonitorNotificationChannelParams{
		ChannelID: channel.ID, MonitorType: "cron", MonitorID: monID,
	}); err != nil {
		t.Fatalf("attach webhook channel: %v", err)
	}
}

func TestReceivePingStart(t *testing.T) {
	authH, monitorH, pingH, pool := testPingHandler(t)

	t.Run("unknown token returns 404", func(t *testing.T) {
		w := doPingStart(t, pingH, "no-such-token")
		if w.Code != http.StatusNotFound {
			t.Fatalf("want 404, got %d", w.Code)
		}
	})

	t.Run("records a run without touching monitor ping state (ADR workers)", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Start ping job")
		token := cronPingToken(t, pool, mon.ID)

		w := doPingStart(t, pingH, token)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}

		var runCount int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM cron_runs WHERE monitor_id = $1", mon.ID).Scan(&runCount); err != nil {
			t.Fatalf("count runs: %v", err)
		}
		if runCount != 1 {
			t.Fatalf("want 1 run recorded, got %d", runCount)
		}

		row := getCronMonitorRow(t, pool, mon.ID)
		if row.Status != db.MonitorStatusWaiting {
			t.Fatalf("want status to remain untouched (waiting), got %q", row.Status)
		}
		if row.LastPingAt.Valid {
			t.Fatal("want last_ping_at untouched by the start ping")
		}
		if row.NextPingAt.Valid {
			t.Fatal("want next_ping_at untouched by the start ping")
		}
	})

	t.Run("completion ping closes the open run and stamps run_started_at (PRD zombie-job-detection)", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Round trip job")
		token := cronPingToken(t, pool, mon.ID)

		if w := doPingStart(t, pingH, token); w.Code != http.StatusOK {
			t.Fatalf("start: want 200, got %d", w.Code)
		}
		if w := doPing(t, pingH, token, nil); w.Code != http.StatusOK {
			t.Fatalf("complete: want 200, got %d", w.Code)
		}

		var completedCount int
		if err := pool.QueryRow(context.Background(),
			"SELECT COUNT(*) FROM cron_runs WHERE monitor_id = $1 AND completed_at IS NOT NULL", mon.ID,
		).Scan(&completedCount); err != nil {
			t.Fatalf("count completed runs: %v", err)
		}
		if completedCount != 1 {
			t.Fatalf("want 1 completed run, got %d", completedCount)
		}

		var hasRunStartedAt bool
		if err := pool.QueryRow(context.Background(),
			"SELECT run_started_at IS NOT NULL FROM cron_pings WHERE monitor_id = $1", mon.ID,
		).Scan(&hasRunStartedAt); err != nil {
			t.Fatalf("query ping run_started_at: %v", err)
		}
		if !hasRunStartedAt {
			t.Fatal("want the completion ping to record run_started_at")
		}
	})

	t.Run("completion ping with no open run is accepted as-is (PRD zombie-job-detection)", func(t *testing.T) {
		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "No start ping job")
		token := cronPingToken(t, pool, mon.ID)

		w := doPing(t, pingH, token, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}

		var runStartedAtIsNull bool
		if err := pool.QueryRow(context.Background(),
			"SELECT run_started_at IS NULL FROM cron_pings WHERE monitor_id = $1", mon.ID,
		).Scan(&runStartedAtIsNull); err != nil {
			t.Fatalf("query ping run_started_at: %v", err)
		}
		if !runStartedAtIsNull {
			t.Fatal("want run_started_at to stay null with no preceding start ping")
		}
	})

	t.Run("recovery alert fires on completion when the closed run had already been flagged stuck (PRD zombie-job-detection)", func(t *testing.T) {
		var gotEvent webhook.Event
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotEvent)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Stuck then completes")
		attachWebhookChannel(t, pool, u, mon.ID, srv.URL)

		token := cronPingToken(t, pool, mon.ID)
		seedCronRun(t, pool, mon.ID, time.Now().Add(-2*time.Hour), true)

		w := doPing(t, pingH, token, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}

		if gotEvent.EventType != "recovery" {
			t.Fatalf("want a recovery webhook event, got %+v", gotEvent)
		}
	})

	t.Run("recovery alert fires when a new start ping supersedes an already-alerted open run (PRD zombie-job-detection)", func(t *testing.T) {
		var gotEvent webhook.Event
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotEvent)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Superseded run")
		attachWebhookChannel(t, pool, u, mon.ID, srv.URL)

		token := cronPingToken(t, pool, mon.ID)
		seedCronRun(t, pool, mon.ID, time.Now().Add(-3*time.Hour), true)

		w := doPingStart(t, pingH, token)
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
		}

		if gotEvent.EventType != "recovery" {
			t.Fatalf("want a recovery webhook event on supersede, got %+v", gotEvent)
		}

		var runCount int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM cron_runs WHERE monitor_id = $1", mon.ID).Scan(&runCount); err != nil {
			t.Fatalf("count runs: %v", err)
		}
		if runCount != 2 {
			t.Fatalf("want both the superseded run and the new run present, got %d", runCount)
		}
	})

	t.Run("a superseded run is over, so later runs send no further recovery for it (PRD zombie-job-detection)", func(t *testing.T) {
		var recoveries atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var e webhook.Event
			_ = json.NewDecoder(r.Body).Decode(&e)
			if e.EventType == "recovery" {
				recoveries.Add(1)
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Superseded once")
		attachWebhookChannel(t, pool, u, mon.ID, srv.URL)

		token := cronPingToken(t, pool, mon.ID)
		seedCronRun(t, pool, mon.ID, time.Now().Add(-3*time.Hour), true)

		// Three ordinary runs after the stuck one: start, then complete.
		for range 3 {
			if w := doPingStart(t, pingH, token); w.Code != http.StatusOK {
				t.Fatalf("start: want 200, got %d", w.Code)
			}
			if w := doPing(t, pingH, token, nil); w.Code != http.StatusOK {
				t.Fatalf("complete: want 200, got %d", w.Code)
			}
		}

		if got := recoveries.Load(); got != 1 {
			t.Fatalf("want one recovery, for the first start that superseded the stuck run, got %d", got)
		}
	})

	// A stuck run marks the monitor down (PRD zombie-job-detection), so its end
	// is the monitor's recovery: one alert, not a second "stuck run recovered".
	t.Run("completing a stuck run that took the monitor down sends one recovery", func(t *testing.T) {
		var events []webhook.Event
		var mu sync.Mutex
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var e webhook.Event
			_ = json.NewDecoder(r.Body).Decode(&e)
			mu.Lock()
			events = append(events, e)
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Stuck and down")
		attachWebhookChannel(t, pool, u, mon.ID, srv.URL)
		token := cronPingToken(t, pool, mon.ID)
		seedCronRun(t, pool, mon.ID, time.Now().Add(-3*time.Hour), true)
		seedCronDown(t, pool, mon.ID, time.Now().Add(-time.Hour))

		if w := doPing(t, pingH, token, nil); w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d", w.Code)
		}

		mu.Lock()
		defer mu.Unlock()
		if len(events) != 1 || events[0].EventType != "recovery" {
			t.Fatalf("want exactly one recovery alert, got %+v", events)
		}
	})

	t.Run("a start ping superseding a stuck run on a down monitor sends nothing", func(t *testing.T) {
		var gotEvent webhook.Event
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotEvent)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Superseded while down")
		attachWebhookChannel(t, pool, u, mon.ID, srv.URL)
		token := cronPingToken(t, pool, mon.ID)
		seedCronRun(t, pool, mon.ID, time.Now().Add(-3*time.Hour), true)
		seedCronDown(t, pool, mon.ID, time.Now().Add(-time.Hour))

		if w := doPingStart(t, pingH, token); w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d", w.Code)
		}

		if gotEvent.EventType != "" {
			t.Fatalf("want no alert while the monitor stays down, got %+v", gotEvent)
		}
	})

	t.Run("no recovery alert when the open run was never flagged stuck", func(t *testing.T) {
		var gotEvent webhook.Event
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotEvent)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		u := signUpTestUser(t, authH, pool)
		mon := createCronMonitor(t, monitorH, u.access, "Never flagged")
		attachWebhookChannel(t, pool, u, mon.ID, srv.URL)

		token := cronPingToken(t, pool, mon.ID)
		if w := doPingStart(t, pingH, token); w.Code != http.StatusOK {
			t.Fatalf("start: want 200, got %d", w.Code)
		}

		w := doPing(t, pingH, token, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("complete: want 200, got %d", w.Code)
		}

		if gotEvent.EventType != "" {
			t.Fatalf("want no alert for a run that was never flagged stuck, got %+v", gotEvent)
		}
	})
}

func TestRealIP(t *testing.T) {
	t.Run("X-Real-IP takes priority", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Header.Set("X-Real-IP", "203.0.113.5")
		r.Header.Set("X-Forwarded-For", "10.0.0.1")
		if got := realIP(r); got != "203.0.113.5" {
			t.Fatalf("want 203.0.113.5, got %q", got)
		}
	})

	t.Run("X-Forwarded-For takes the first hop", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.1, 10.0.0.2")
		if got := realIP(r); got != "203.0.113.9" {
			t.Fatalf("want 203.0.113.9, got %q", got)
		}
	})

	t.Run("falls back to RemoteAddr, stripping the port", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = "198.51.100.7:54321"
		if got := realIP(r); got != "198.51.100.7" {
			t.Fatalf("want 198.51.100.7, got %q", got)
		}
	})
}

func cronPingToken(t *testing.T, pool *pgxpool.Pool, monitorID string) string {
	t.Helper()
	var token string
	if err := pool.QueryRow(context.Background(), "SELECT ping_token FROM cron_monitors WHERE id = $1", monitorID).Scan(&token); err != nil {
		t.Fatalf("lookup ping token: %v", err)
	}
	return token
}

func getCronMonitorRow(t *testing.T, pool *pgxpool.Pool, monitorID string) db.CronMonitor {
	t.Helper()
	var m db.CronMonitor
	if err := pool.QueryRow(context.Background(),
		"SELECT id, org_id, name, schedule, grace_period_mins, ping_token, status, alerts_enabled, max_alerts_per_incident, last_ping_at, next_ping_at, created_at, updated_at FROM cron_monitors WHERE id = $1",
		monitorID,
	).Scan(
		&m.ID, &m.OrgID, &m.Name, &m.Schedule, &m.GracePeriodMins, &m.PingToken, &m.Status, &m.AlertsEnabled,
		&m.MaxAlertsPerIncident, &m.LastPingAt, &m.NextPingAt, &m.CreatedAt, &m.UpdatedAt,
	); err != nil {
		t.Fatalf("lookup monitor: %v", err)
	}
	return m
}

func seedCronDown(t *testing.T, pool *pgxpool.Pool, monitorID string, startedAt time.Time) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), "UPDATE cron_monitors SET status = 'down' WHERE id = $1", monitorID); err != nil {
		t.Fatalf("seed monitor down: %v", err)
	}
	if _, err := pool.Exec(context.Background(),
		"INSERT INTO cron_incidents (monitor_id, started_at) VALUES ($1, $2)", monitorID, startedAt,
	); err != nil {
		t.Fatalf("seed open incident: %v", err)
	}
}

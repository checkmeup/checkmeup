package worker

// Integration tests for the background worker (goroutine-per-tick scheduler,
// ADR workers). Same conventions as the handler package's tests: real Postgres
// (ADR testing), DATABASE_URL from the environment with a `mise run db`-matching
// fallback. This is a different package from internal/handler, so fixtures
// are created directly via db.Queries rather than through the HTTP handlers
// — that's also more honest about what the worker actually depends on.
//
// telegram.Client/email.Sender are constructed with no token/API key, same
// as the handler tests: telegram.SendMessage errors immediately (no network
// call) when there's no bot token, while email.Sender silently no-ops with a
// nil error when there's no Resend key (ADR alerting). dispatchAlert's tests
// exploit that asymmetry deliberately — it's the only way to exercise a
// real "alert delivered" code path without live credentials.
//
// CheckTLS's success path (a real, currently-valid certificate) isn't
// covered — it hardcodes the system trust store with no way to inject a
// custom root, so only the connection-error path is testable without a live
// network dependency on a real public host. Same boundary as billing.go's
// CreateCheckout and settings.go's TestTelegram.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/email"
	"github.com/checkmeup/checkmeup/internal/rdap"
	"github.com/checkmeup/checkmeup/internal/slack"
	"github.com/checkmeup/checkmeup/internal/telegram"
	"github.com/checkmeup/checkmeup/internal/twilio"
	"github.com/checkmeup/checkmeup/internal/webhook"
	"github.com/checkmeup/checkmeup/internal/whois"
)

// testDatabaseURL is DATABASE_URL, or `mise run db`'s database without it.
func testDatabaseURL() string {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://checkmeup:checkmeup@localhost:5432/checkmeup?sslmode=disable"
	}
	return url
}

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), testDatabaseURL())
	if err != nil {
		t.Fatalf("connect to test db: %v", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		t.Fatalf("ping test db: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// testOrg creates a bare org with no notification channels — tests that need
// a deliverable channel create one explicitly via testNotificationChannel,
// since dispatchAlert reads monitor_notification_channels, not org fields
// (ADR alerting).
func testOrg(t *testing.T, queries *db.Queries, pool *pgxpool.Pool) db.Org {
	t.Helper()
	org, err := queries.CreateOrg(context.Background(), "test-"+uuid.NewString())
	if err != nil {
		t.Fatalf("create test org: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM orgs WHERE id = $1", org.ID)
	})
	return org
}

// testNotificationChannel creates an enabled channel for orgID. Caller still
// needs attachNotificationChannel to wire it to a specific monitor.
// upgradeOrgPlan bumps a test org to plan — sms credit consumption (ADR billing)
// is 0 on the default Hobby plan, so tests exercising the actual Twilio send
// path (rather than credit exhaustion itself) need a paid plan first.
func upgradeOrgPlan(t *testing.T, queries *db.Queries, orgID uuid.UUID, plan db.Plan) {
	t.Helper()
	if _, err := queries.UpdateOrgPlan(context.Background(), db.UpdateOrgPlanParams{
		ID: orgID, Plan: plan, BillingCycle: "monthly", SubscriptionStatus: "active",
	}); err != nil {
		t.Fatalf("upgrade org plan: %v", err)
	}
}

func testNotificationChannel(t *testing.T, queries *db.Queries, orgID uuid.UUID, channelType db.NotificationChannelType, config map[string]string) db.NotificationChannel {
	t.Helper()
	configBytes, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("marshal channel config: %v", err)
	}
	c, err := queries.CreateNotificationChannel(context.Background(), db.CreateNotificationChannelParams{
		OrgID: orgID, Type: channelType, Name: string(channelType), Config: configBytes,
	})
	if err != nil {
		t.Fatalf("create test notification channel: %v", err)
	}
	return c
}

func attachNotificationChannel(t *testing.T, queries *db.Queries, channelID uuid.UUID, monitorType string, monitorID uuid.UUID) {
	t.Helper()
	if err := queries.InsertMonitorNotificationChannel(context.Background(), db.InsertMonitorNotificationChannelParams{
		ChannelID: channelID, MonitorType: monitorType, MonitorID: monitorID,
	}); err != nil {
		t.Fatalf("attach test notification channel: %v", err)
	}
}

// testUser creates a user for orgID, so dispatchAlert's no-channel fallback
// (ADR alerting: email every user in the org) has someone to email.
func testUser(t *testing.T, queries *db.Queries, orgID uuid.UUID) db.User {
	t.Helper()
	u, err := queries.CreateUser(context.Background(), db.CreateUserParams{
		OrgID: orgID, Email: "user-" + uuid.NewString() + "@example.com", PasswordHash: "x",
	})
	if err != nil {
		t.Fatalf("create test user: %v", err)
	}
	return u
}

func testCronMonitor(t *testing.T, queries *db.Queries, orgID uuid.UUID, schedule string) db.CronMonitor {
	t.Helper()
	m, err := queries.CreateCronMonitor(context.Background(), db.CreateCronMonitorParams{
		OrgID: orgID, Name: "Cron monitor", Schedule: schedule, GracePeriodMins: 5,
		PingToken: uuid.NewString(), MaxAlertsPerIncident: 3,
	})
	if err != nil {
		t.Fatalf("create test cron monitor: %v", err)
	}
	return m
}

func testUptimeMonitor(t *testing.T, queries *db.Queries, orgID uuid.UUID, url string) db.UptimeMonitor {
	t.Helper()
	m, err := queries.CreateUptimeMonitor(context.Background(), db.CreateUptimeMonitorParams{
		OrgID: orgID, Name: "Uptime monitor", Url: url, IntervalMins: 10, MaxAlertsPerIncident: 3,
		KeywordMode: db.KeywordModeContains, JsonAssertions: []byte("[]"),
		MaxResponseTimeMs: 10000, HttpMethod: db.HttpMethodGET, AcceptedStatusCodes: []int32{200},
	})
	if err != nil {
		t.Fatalf("create test uptime monitor: %v", err)
	}
	return m
}

func testSSLMonitor(t *testing.T, queries *db.Queries, orgID uuid.UUID, hostname string) db.SslMonitor {
	t.Helper()
	m, err := queries.CreateSSLMonitor(context.Background(), db.CreateSSLMonitorParams{
		OrgID: orgID, Name: "SSL monitor", Hostname: hostname, ExpiryThresholds: []int32{30, 14, 7},
	})
	if err != nil {
		t.Fatalf("create test ssl monitor: %v", err)
	}
	return m
}

func testDomainMonitor(t *testing.T, queries *db.Queries, orgID uuid.UUID, domain string) db.DomainMonitor {
	t.Helper()
	m, err := queries.CreateDomainMonitor(context.Background(), db.CreateDomainMonitorParams{
		OrgID: orgID, Name: "Domain monitor", Domain: domain, ExpiryThresholds: []int32{30, 14, 7},
	})
	if err != nil {
		t.Fatalf("create test domain monitor: %v", err)
	}
	return m
}

// testPortMonitor creates a port monitor pointed at host:port with
// AlertAfterNFailures left at 0, matching testUptimeMonitor's convention
// (see TestCheckUptimeMonitors) — the first failing check is already enough
// to trip it down.
func testPortMonitor(t *testing.T, queries *db.Queries, orgID uuid.UUID, host string, port int32, expectedState db.PortExpectedState) db.PortMonitor {
	t.Helper()
	m, err := queries.CreatePortMonitor(context.Background(), db.CreatePortMonitorParams{
		OrgID: orgID, Name: "Port monitor", Host: host, Port: port,
		ExpectedState: expectedState, IntervalMins: 10, MaxAlertsPerIncident: 3,
	})
	if err != nil {
		t.Fatalf("create test port monitor: %v", err)
	}
	return m
}

// openTCPPort starts a local listener that accepts (and immediately drops)
// connections, simulating a reachable port for performTCPCheck. Returns the
// host/port to point a monitor at and a closer the caller must call.
func openTCPPort(t *testing.T) (host string, port int32, closeFn func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()
	host, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split host/port: %v", err)
	}
	if _, err := fmt.Sscanf(portStr, "%d", &port); err != nil {
		t.Fatalf("parse port: %v", err)
	}
	return host, port, func() { _ = ln.Close() }
}

// freeTCPPort returns a host/port that nothing is listening on — obtained by
// binding then immediately releasing, so it's a real ephemeral port rather
// than a guessed number, keeping the "closed" case honest.
func freeTCPPort(t *testing.T) (host string, port int32) {
	t.Helper()
	host, port, closeFn := openTCPPort(t)
	closeFn()
	return host, port
}

// listenOnPort starts a listener on a specific, already-known host:port —
// used to simulate a monitored service coming back up on the same address a
// freeTCPPort call previously released. Small window between free and
// re-bind; accepted the same way the rest of this file accepts real sockets
// over mocks for TCP checks.
func listenOnPort(t *testing.T, host string, port int32) (string, int32, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", net.JoinHostPort(host, fmt.Sprintf("%d", port)))
	if err != nil {
		t.Fatalf("listen on %s:%d: %v", host, port, err)
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()
	return host, port, func() { _ = ln.Close() }
}

func getCronStatus(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) string {
	t.Helper()
	var status string
	if err := pool.QueryRow(context.Background(), "SELECT status FROM cron_monitors WHERE id = $1", id).Scan(&status); err != nil {
		t.Fatalf("query cron status: %v", err)
	}
	return status
}

func getUptimeRow(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) (status string, consecutiveFailures int32) {
	t.Helper()
	if err := pool.QueryRow(context.Background(),
		"SELECT status, consecutive_failures FROM uptime_monitors WHERE id = $1", id,
	).Scan(&status, &consecutiveFailures); err != nil {
		t.Fatalf("query uptime row: %v", err)
	}
	return status, consecutiveFailures
}

func getPortRow(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) (status string, consecutiveFailures int32) {
	t.Helper()
	if err := pool.QueryRow(context.Background(),
		"SELECT status, consecutive_failures FROM port_monitors WHERE id = $1", id,
	).Scan(&status, &consecutiveFailures); err != nil {
		t.Fatalf("query port row: %v", err)
	}
	return status, consecutiveFailures
}

func forceDueNow(t *testing.T, pool *pgxpool.Pool, table string, id uuid.UUID) {
	t.Helper()
	col := "next_check_at"
	if table == "cron_monitors" {
		col = "next_ping_at"
	}
	if _, err := pool.Exec(context.Background(), "UPDATE "+table+" SET "+col+" = NOW() WHERE id = $1", id); err != nil {
		t.Fatalf("force due: %v", err)
	}
}

func disableAlerts(t *testing.T, pool *pgxpool.Pool, table string, id uuid.UUID) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), "UPDATE "+table+" SET alerts_enabled = false WHERE id = $1", id); err != nil {
		t.Fatalf("disable alerts: %v", err)
	}
}

// webhookRecorder starts a server that counts the webhook events it receives,
// and attaches it to the monitor as a webhook channel.
func webhookRecorder(t *testing.T, queries *db.Queries, orgID uuid.UUID, monitorType string, monitorID uuid.UUID) func() int {
	t.Helper()
	var mu sync.Mutex
	count := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		count++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	channel := testNotificationChannel(t, queries, orgID, db.NotificationChannelTypeWebhook, map[string]string{"url": srv.URL, "secret": "shh"})
	attachNotificationChannel(t, queries, channel.ID, monitorType, monitorID)
	return func() int {
		mu.Lock()
		defer mu.Unlock()
		return count
	}
}

// ─── pure function tests ──────────────────────────────────────────────────

func TestChannelConfigValue(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		key  string
		want string
	}{
		{"present", `{"chatId":"123"}`, "chatId", "123"},
		{"trims whitespace", `{"email":"  a@b.com  "}`, "email", "a@b.com"},
		{"missing key", `{"chatId":"123"}`, "email", ""},
		{"invalid JSON", `not json`, "chatId", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := channelConfigValue([]byte(tc.raw), tc.key); got != tc.want {
				t.Fatalf("channelConfigValue(%q, %q) = %q, want %q", tc.raw, tc.key, got, tc.want)
			}
		})
	}
}

func TestKeywordCheckPasses(t *testing.T) {
	cases := []struct {
		name          string
		body, keyword string
		mode          db.KeywordMode
		caseSensitive bool
		want          bool
	}{
		{"contains, present", "Welcome back", "Welcome", db.KeywordModeContains, false, true},
		{"contains, absent", "Goodbye", "Welcome", db.KeywordModeContains, false, false},
		{"contains, case-insensitive by default", "welcome back", "Welcome", db.KeywordModeContains, false, true},
		{"contains, case-sensitive mismatch", "welcome back", "Welcome", db.KeywordModeContains, true, false},
		{"not_contains, absent passes", "Goodbye", "Welcome", db.KeywordModeNotContains, false, true},
		{"not_contains, present fails", "Welcome back", "Welcome", db.KeywordModeNotContains, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := keywordCheckPasses(tc.body, tc.keyword, tc.mode, tc.caseSensitive); got != tc.want {
				t.Fatalf("keywordCheckPasses(...) = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestKeywordFailureReason(t *testing.T) {
	if got := keywordFailureReason(db.KeywordModeContains); got != "Keyword not found" {
		t.Fatalf("want 'Keyword not found', got %q", got)
	}
	if got := keywordFailureReason(db.KeywordModeNotContains); got != "Keyword found" {
		t.Fatalf("want 'Keyword found', got %q", got)
	}
}

func TestHTTPStatusDesc(t *testing.T) {
	if got := httpStatusDesc(0); got != "timeout / connection error" {
		t.Fatalf("want timeout description, got %q", got)
	}
	if got := httpStatusDesc(404); got != "HTTP 404" {
		t.Fatalf("want 'HTTP 404', got %q", got)
	}
}

// ─── performHTTPCheck (local httptest.Server, no live network) ───────────

// baseUptimeCheckMonitor returns a db.UptimeMonitor with the fields the DB
// now guarantees NOT NULL on every real row (HttpMethod, MaxResponseTimeMs,
// AcceptedStatusCodes) — performHTTPCheck derives the request method and
// context timeout straight from these, so a zero-value monitor would form
// an already-expired context and fail every check before it starts.
func baseUptimeCheckMonitor(url string) db.UptimeMonitor {
	return db.UptimeMonitor{
		Url:                 url,
		HttpMethod:          db.HttpMethodGET,
		MaxResponseTimeMs:   10000,
		AcceptedStatusCodes: []int32{200},
	}
}

func TestPerformHTTPCheck(t *testing.T) {
	t.Run("200 with no keyword is up", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		code, _, isUp, reason := performHTTPCheck(baseUptimeCheckMonitor(srv.URL), &http.Client{Timeout: 10 * time.Second})
		if code != 200 || !isUp || reason != "" {
			t.Fatalf("want (200, up, \"\"), got (%d, %v, %q)", code, isUp, reason)
		}
	})

	t.Run("non-200 is down with the status code in the reason", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		code, _, isUp, reason := performHTTPCheck(baseUptimeCheckMonitor(srv.URL), &http.Client{Timeout: 10 * time.Second})
		if code != 500 || isUp || reason != "HTTP 500" {
			t.Fatalf("want (500, down, HTTP 500), got (%d, %v, %q)", code, isUp, reason)
		}
	})

	t.Run("connection error is down with no status code", func(t *testing.T) {
		code, _, isUp, reason := performHTTPCheck(baseUptimeCheckMonitor("http://127.0.0.1:1"), &http.Client{Timeout: 10 * time.Second})
		if code != 0 || isUp || reason != "timeout / connection error" {
			t.Fatalf("want (0, down, timeout), got (%d, %v, %q)", code, isUp, reason)
		}
	})

	t.Run("keyword present (contains mode) is up", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprint(w, "Welcome back, friend")
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.Keyword = pgtype.Text{String: "Welcome", Valid: true}
		m.KeywordMode = db.KeywordModeContains
		_, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if !isUp || reason != "" {
			t.Fatalf("want up with no failure reason, got isUp=%v reason=%q", isUp, reason)
		}
	})

	t.Run("keyword absent (contains mode) is down", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprint(w, "Goodbye")
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.Keyword = pgtype.Text{String: "Welcome", Valid: true}
		m.KeywordMode = db.KeywordModeContains
		_, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if isUp || reason != "Keyword not found" {
			t.Fatalf("want down/Keyword not found, got isUp=%v reason=%q", isUp, reason)
		}
	})

	t.Run("keyword present (not_contains mode) is down", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprint(w, "Under maintenance")
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.Keyword = pgtype.Text{String: "maintenance", Valid: true}
		m.KeywordMode = db.KeywordModeNotContains
		_, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if isUp || reason != "Keyword found" {
			t.Fatalf("want down/Keyword found, got isUp=%v reason=%q", isUp, reason)
		}
	})

	t.Run("non-200 short-circuits before the keyword check", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = fmt.Fprint(w, "Welcome back") // keyword would pass if checked
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.Keyword = pgtype.Text{String: "Welcome", Valid: true}
		m.KeywordMode = db.KeywordModeContains
		_, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if isUp || reason != "HTTP 503" {
			t.Fatalf("want the status code to win over the keyword, got isUp=%v reason=%q", isUp, reason)
		}
	})

	t.Run("a passing JSON assertion is up", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprint(w, `{"status":"ok"}`)
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.JsonAssertions = []byte(`[{"path":"$.status","comparator":"equals","expected":"ok"}]`)
		_, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if !isUp || reason != "" {
			t.Fatalf("want up with no failure reason, got isUp=%v reason=%q", isUp, reason)
		}
	})

	t.Run("a failing JSON assertion is down with the assertion failure as the reason", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprint(w, `{"status":"degraded"}`)
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.JsonAssertions = []byte(`[{"path":"$.status","comparator":"equals","expected":"ok"}]`)
		_, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if isUp || !strings.Contains(reason, "JSON assertion failed") {
			t.Fatalf("want down with a JSON assertion failure reason, got isUp=%v reason=%q", isUp, reason)
		}
	})

	t.Run("HEAD method is issued when configured", func(t *testing.T) {
		var gotMethod string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotMethod = r.Method
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.HttpMethod = db.HttpMethodHEAD
		_, _, isUp, _ := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if !isUp || gotMethod != http.MethodHead {
			t.Fatalf("want HEAD request and up, got method=%q isUp=%v", gotMethod, isUp)
		}
	})

	t.Run("a non-default accepted status code is up", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.AcceptedStatusCodes = []int32{200, 201}
		code, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if code != 201 || !isUp || reason != "" {
			t.Fatalf("want (201, up, \"\"), got (%d, %v, %q)", code, isUp, reason)
		}
	})

	t.Run("a response slower than the configured timeout is down", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(50 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.MaxResponseTimeMs = 10
		_, _, isUp, reason := performHTTPCheck(m, &http.Client{})
		if isUp || reason != "timeout / connection error" {
			t.Fatalf("want down/timeout, got isUp=%v reason=%q", isUp, reason)
		}
	})
	t.Run("with several JSON assertions, one failing is enough to be down", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprint(w, `{"status":"ok","version":2,"db":{"healthy":true}}`)
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.JsonAssertions = []byte(`[
			{"path":"$.status","comparator":"equals","expected":"ok"},
			{"path":"$.version","comparator":"greater_than","expected":"5"},
			{"path":"$.db.healthy","comparator":"equals","expected":"true"}
		]`)
		_, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if isUp || !strings.Contains(reason, "$.version") {
			t.Fatalf("want down on the failing $.version assertion, got isUp=%v reason=%q", isUp, reason)
		}
	})

	t.Run("accepted status codes are checked against the final response after redirects", func(t *testing.T) {
		cases := []struct {
			name       string
			finalCode  int
			accepted   []int32
			wantUp     bool
			wantReason string
		}{
			{"a redirect to an accepted code is up", http.StatusCreated, []int32{201}, true, ""},
			{"a redirect to a refused code is down, even with the redirect's code accepted", http.StatusInternalServerError, []int32{200, 302}, false, "HTTP 500"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				mux := http.NewServeMux()
				mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, "/final", http.StatusFound)
				})
				mux.HandleFunc("/final", func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(tc.finalCode)
				})
				srv := httptest.NewServer(mux)
				defer srv.Close()

				// The real checks' client, with a transport that may reach
				// the local test server.
				client := *uptimeCheckClient()
				client.Transport = srv.Client().Transport

				m := baseUptimeCheckMonitor(srv.URL + "/start")
				m.AcceptedStatusCodes = tc.accepted
				code, _, isUp, reason := performHTTPCheck(m, &client)
				if code != tc.finalCode || isUp != tc.wantUp || reason != tc.wantReason {
					t.Fatalf("want (%d, up=%v, %q), got (%d, up=%v, %q)", tc.finalCode, tc.wantUp, tc.wantReason, code, isUp, reason)
				}
			})
		}
	})

	t.Run("only the first 512 KB of the body is searched for the keyword, whatever its Content-Length", func(t *testing.T) {
		const limit = 512 * 1024
		cases := []struct {
			name          string
			body          string
			contentLength bool
			wantUp        bool
		}{
			{"keyword ending at 512 KB, with Content-Length", strings.Repeat("a", limit-len("NEEDLE")) + "NEEDLE", true, true},
			{"keyword just past 512 KB, with Content-Length", strings.Repeat("a", limit) + "NEEDLE", true, false},
			{"keyword just past 512 KB, chunked without Content-Length", strings.Repeat("a", limit) + "NEEDLE", false, false},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if tc.contentLength {
						w.Header().Set("Content-Length", fmt.Sprint(len(tc.body)))
					} else {
						w.(http.Flusher).Flush() // sends the headers now, so the body goes out chunked
					}
					_, _ = io.WriteString(w, tc.body)
				}))
				defer srv.Close()

				m := baseUptimeCheckMonitor(srv.URL)
				m.Keyword = pgtype.Text{String: "NEEDLE", Valid: true}
				m.KeywordMode = db.KeywordModeContains
				_, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
				if isUp != tc.wantUp {
					t.Fatalf("want up=%v, got up=%v reason=%q", tc.wantUp, isUp, reason)
				}
			})
		}
	})

	// A monitor on a large file would otherwise download it on every check,
	// until its timeout, and fill the worker's link for every other check.
	t.Run("with no keyword or assertion, the body isn't downloaded", func(t *testing.T) {
		written := make(chan int64, 1)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			chunk := make([]byte, 64*1024)
			var n int64
			// Writes until the client goes away, or 1 GB at most.
			for n < 1<<30 {
				if _, err := w.Write(chunk); err != nil {
					break
				}
				n += int64(len(chunk))
			}
			written <- n
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.MaxResponseTimeMs = 3000
		_, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if !isUp {
			t.Fatalf("want up, got down: %q", reason)
		}
		if n := <-written; n > 16<<20 {
			t.Fatalf("want the body left unread, server got %d MB out", n>>20)
		}
	})

	// A not_contains check passing on the half that arrived would hide the
	// outage.
	t.Run("a body cut off by the timeout is down, not checked as it is", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, "<html>partial")
			w.(http.Flusher).Flush()
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
		}))
		defer srv.Close()

		m := baseUptimeCheckMonitor(srv.URL)
		m.MaxResponseTimeMs = 500
		m.Keyword = pgtype.Text{String: "Internal Server Error", Valid: true}
		m.KeywordMode = db.KeywordModeNotContains
		_, _, isUp, reason := performHTTPCheck(m, &http.Client{Timeout: 10 * time.Second})
		if isUp || reason != "timeout / connection error" {
			t.Fatalf("want down with %q, got up=%v reason=%q", "timeout / connection error", isUp, reason)
		}
	})
}

// ─── JSON assertions (pure functions) ─────────────────────────────────────

func TestEvaluateJsonAssertion(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		a       jsonAssertion
		wantOK  bool
		wantMsg string // only checked when non-empty
	}{
		{
			name:   "equals passes",
			body:   `{"status":"ok"}`,
			a:      jsonAssertion{Path: "$.status", Comparator: "equals", Expected: "ok"},
			wantOK: true,
		},
		{
			name:    "equals fails",
			body:    `{"status":"degraded"}`,
			a:       jsonAssertion{Path: "$.status", Comparator: "equals", Expected: "ok"},
			wantOK:  false,
			wantMsg: `JSON assertion failed: "$.status" equals "ok" (got "degraded")`,
		},
		{
			name:   "not_equals passes",
			body:   `{"status":"degraded"}`,
			a:      jsonAssertion{Path: "$.status", Comparator: "not_equals", Expected: "ok"},
			wantOK: true,
		},
		{
			name:   "contains passes (default comparator)",
			body:   `{"message":"all systems nominal"}`,
			a:      jsonAssertion{Path: "$.message", Comparator: "contains", Expected: "nominal"},
			wantOK: true,
		},
		{
			name:   "nested path resolves",
			body:   `{"data":{"health":{"status":"ok"}}}`,
			a:      jsonAssertion{Path: "$.data.health.status", Comparator: "equals", Expected: "ok"},
			wantOK: true,
		},
		{
			name:    "missing path fails with a not-found reason",
			body:    `{"status":"ok"}`,
			a:       jsonAssertion{Path: "$.missing", Comparator: "equals", Expected: "ok"},
			wantOK:  false,
			wantMsg: `JSON path "$.missing" not found`,
		},
		{
			name:    "path through a non-object segment fails",
			body:    `{"status":"ok"}`,
			a:       jsonAssertion{Path: "$.status.nested", Comparator: "equals", Expected: "ok"},
			wantOK:  false,
			wantMsg: `JSON path "$.status.nested" not found`,
		},
		{
			name:    "invalid JSON body fails",
			body:    `not json`,
			a:       jsonAssertion{Path: "$.status", Comparator: "equals", Expected: "ok"},
			wantOK:  false,
			wantMsg: "response is not valid JSON",
		},
		{
			name:   "greater_than passes",
			body:   `{"uptime":99.95}`,
			a:      jsonAssertion{Path: "$.uptime", Comparator: "greater_than", Expected: "99"},
			wantOK: true,
		},
		{
			name:   "less_than fails",
			body:   `{"latency":250}`,
			a:      jsonAssertion{Path: "$.latency", Comparator: "less_than", Expected: "100"},
			wantOK: false,
		},
		{
			name:   "greater_than with a non-numeric actual value fails closed",
			body:   `{"count":"not-a-number"}`,
			a:      jsonAssertion{Path: "$.count", Comparator: "greater_than", Expected: "5"},
			wantOK: false,
		},
		{
			name:   "boolean value coerces to true/false",
			body:   `{"healthy":true}`,
			a:      jsonAssertion{Path: "$.healthy", Comparator: "equals", Expected: "true"},
			wantOK: true,
		},
		{
			name:   "null value coerces to the string null",
			body:   `{"error":null}`,
			a:      jsonAssertion{Path: "$.error", Comparator: "equals", Expected: "null"},
			wantOK: true,
		},
		{
			name:   "integer-valued float renders without a decimal point",
			body:   `{"count":42}`,
			a:      jsonAssertion{Path: "$.count", Comparator: "equals", Expected: "42"},
			wantOK: true,
		},
		{
			name:   "a leading '.' on the path is tolerated the same as '$.'",
			body:   `{"status":"ok"}`,
			a:      jsonAssertion{Path: ".status", Comparator: "equals", Expected: "ok"},
			wantOK: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg, ok := evaluateJsonAssertion(tc.body, tc.a)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (msg: %q)", ok, tc.wantOK, msg)
			}
			if tc.wantMsg != "" && msg != tc.wantMsg {
				t.Fatalf("msg = %q, want %q", msg, tc.wantMsg)
			}
		})
	}
}

func TestJsonValueToString(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want string
	}{
		{"string", "hello", "hello"},
		{"true", true, "true"},
		{"false", false, "false"},
		{"nil", nil, "null"},
		{"whole-number float", float64(42), "42"},
		{"fractional float", 3.14, "3.14"},
		{"array falls back to JSON encoding", []any{"a", "b"}, `["a","b"]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := jsonValueToString(tc.in); got != tc.want {
				t.Fatalf("jsonValueToString(%v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseNumericPair(t *testing.T) {
	if _, _, ok := parseNumericPair("12.5", "10"); !ok {
		t.Fatal("want ok for two valid numbers")
	}
	if _, _, ok := parseNumericPair("abc", "10"); ok {
		t.Fatal("want not-ok when actual isn't numeric")
	}
	if _, _, ok := parseNumericPair("10", "abc"); ok {
		t.Fatal("want not-ok when expected isn't numeric")
	}
}

func TestPerformTLSCheck(t *testing.T) {
	t.Run("connection error", func(t *testing.T) {
		// .invalid is reserved (RFC 2606) to never resolve — a hermetic way
		// to force a DNS failure without depending on a live host being down.
		_, _, _, err := CheckTLS("this-host-does-not-exist.invalid")
		if err == nil {
			t.Fatal("want an error for an unresolvable host")
		}
	})
}

// ─── dispatchAlert ─────────────────────────────────────────────────────────

func TestDispatchAlert(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	tg := telegram.NewClient("")  // no token: SendMessage always errors, no network call
	mailer := email.NewSender("") // no API key: SendAlertEmail no-ops with a nil error (ADR alerting)
	// Webhook/Slack subtests below POST to a local httptest server, which
	// NewClient's SSRF protections (loopback blocked) would refuse to dial —
	// not exercised here, see webhook_test.go.
	wh := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
	sl := slack.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
	sm := twilio.NewClient("", "", "", "", "") // not configured: Send always errors, no network call
	logger := testLogger()
	n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, Slack: sl, SMS: sm, Logger: logger}
	msg := AlertMessage{Telegram: "down", EmailSubject: "down", EmailHTML: "<p>down</p>"}

	t.Run("no channel attached and no org user falls back to nothing", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: uuid.New()}, msg)
		if sent {
			t.Fatal("want no alert delivered with no channel attached and no org user")
		}
	})

	t.Run("no channel attached falls back to emailing every org user (ADR alerting)", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		testUser(t, queries, org.ID)
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: uuid.New()}, msg)
		if !sent {
			t.Fatal("want the fallback email to org users to count as delivered")
		}
	})

	t.Run("telegram channel attached but unreachable in this environment does not count as delivered", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeTelegram, map[string]string{"chatId": "123"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, msg)
		if sent {
			t.Fatal("want telegram-only delivery to fail with no bot token configured, and the email fallback to also report unsent since this org has no user")
		}
	})

	t.Run("email channel succeeds (no-op-safe in dev) even when a telegram channel on the same monitor fails", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		tgChannel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeTelegram, map[string]string{"chatId": "123"})
		emailChannel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeEmail, map[string]string{"email": "a@b.com"})
		attachNotificationChannel(t, queries, tgChannel.ID, "cron", monitorID)
		attachNotificationChannel(t, queries, emailChannel.ID, "cron", monitorID)

		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, msg)
		if !sent {
			t.Fatal("want the email channel's success to count as delivered, even though the telegram channel failed")
		}
	})

	t.Run("webhook channel without a Webhook event on the message does not count as delivered", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": "https://example.com/hook", "secret": "shh"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		// msg has no Webhook field set — call sites that haven't been
		// updated to build one shouldn't crash, just skip the channel.
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, msg)
		if sent {
			t.Fatal("want no delivery when the message carries no webhook event")
		}
	})

	t.Run("webhook channel delivers and records success on the channel row", func(t *testing.T) {
		var gotSig string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotSig = r.Header.Get(webhook.SignatureHeader)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": srv.URL, "secret": "shh"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		webhookMsg := AlertMessage{Webhook: &webhook.Event{EventType: "down", MonitorName: "X", MonitorType: "cron"}}
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, webhookMsg)
		if !sent {
			t.Fatal("want the webhook delivery to count as sent")
		}
		if gotSig == "" {
			t.Fatal("want the request to carry a signature header")
		}

		updated, err := queries.GetNotificationChannel(context.Background(), db.GetNotificationChannelParams{ID: channel.ID, OrgID: org.ID})
		if err != nil {
			t.Fatalf("get channel: %v", err)
		}
		if updated.LastDeliveryStatus.String != "success" {
			t.Fatalf("want last_delivery_status success, got %q", updated.LastDeliveryStatus.String)
		}
		if updated.LastDeliveryDetail.String != "200" {
			t.Fatalf("want last_delivery_detail 200, got %q", updated.LastDeliveryDetail.String)
		}
		if !updated.LastDeliveryAt.Valid {
			t.Fatal("want last_delivery_at set")
		}
	})

	t.Run("webhook channel records failure on a non-2xx response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": srv.URL, "secret": "shh"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		webhookMsg := AlertMessage{Webhook: &webhook.Event{EventType: "down", MonitorName: "X", MonitorType: "cron"}}
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, webhookMsg)
		if sent {
			t.Fatal("want a 500 response to not count as delivered")
		}

		updated, err := queries.GetNotificationChannel(context.Background(), db.GetNotificationChannelParams{ID: channel.ID, OrgID: org.ID})
		if err != nil {
			t.Fatalf("get channel: %v", err)
		}
		if updated.LastDeliveryStatus.String != "failed" {
			t.Fatalf("want last_delivery_status failed, got %q", updated.LastDeliveryStatus.String)
		}
		if updated.LastDeliveryDetail.String != "500" {
			t.Fatalf("want last_delivery_detail 500, got %q", updated.LastDeliveryDetail.String)
		}
	})

	t.Run("slack channel without a Slack message on the alert does not count as delivered", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSlack, map[string]string{"url": "https://hooks.slack.com/services/x"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		// msg has no Slack field set — same guard as the webhook case above.
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, msg)
		if sent {
			t.Fatal("want no delivery when the message carries no Slack payload")
		}
	})

	t.Run("slack channel delivers and records success on the channel row", func(t *testing.T) {
		var gotBody slack.Message
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSlack, map[string]string{"url": srv.URL})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		alertMsg := AlertMessage{Slack: &slack.Message{Text: "down"}}
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, alertMsg)
		if !sent {
			t.Fatal("want the Slack delivery to count as sent")
		}
		if gotBody.Text != "down" {
			t.Fatalf("want the posted body to carry the message text, got %+v", gotBody)
		}

		updated, err := queries.GetNotificationChannel(context.Background(), db.GetNotificationChannelParams{ID: channel.ID, OrgID: org.ID})
		if err != nil {
			t.Fatalf("get channel: %v", err)
		}
		if updated.LastDeliveryStatus.String != "success" {
			t.Fatalf("want last_delivery_status success, got %q", updated.LastDeliveryStatus.String)
		}
		if updated.LastDeliveryDetail.String != "200" {
			t.Fatalf("want last_delivery_detail 200, got %q", updated.LastDeliveryDetail.String)
		}
	})

	t.Run("slack channel records failure on a non-2xx response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSlack, map[string]string{"url": srv.URL})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		alertMsg := AlertMessage{Slack: &slack.Message{Text: "down"}}
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, alertMsg)
		if sent {
			t.Fatal("want a 500 response to not count as delivered")
		}

		updated, err := queries.GetNotificationChannel(context.Background(), db.GetNotificationChannelParams{ID: channel.ID, OrgID: org.ID})
		if err != nil {
			t.Fatalf("get channel: %v", err)
		}
		if updated.LastDeliveryStatus.String != "failed" {
			t.Fatalf("want last_delivery_status failed, got %q", updated.LastDeliveryStatus.String)
		}
		if updated.LastDeliveryDetail.String != "500" {
			t.Fatalf("want last_delivery_detail 500, got %q", updated.LastDeliveryDetail.String)
		}
	})

	t.Run("slack channel with no configured URL does not count as delivered", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSlack, map[string]string{})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		alertMsg := AlertMessage{Slack: &slack.Message{Text: "down"}}
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, alertMsg)
		if sent {
			t.Fatal("want no delivery when the channel has no configured URL")
		}
	})

	t.Run("sms channel without an SMS string on the alert does not count as delivered", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{"phone_number": "+15005550006"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		// msg has no SMS field set — same guard as the webhook/slack cases above.
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, msg)
		if sent {
			t.Fatal("want no delivery when the message carries no SMS text")
		}
	})

	t.Run("sms channel attempts a send and records failure when Twilio isn't configured", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		upgradeOrgPlan(t, queries, org.ID, db.PlanSolo) // Hobby has 0 sms credits — would fail on quota before ever reaching Twilio
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{"phone_number": "+15005550006"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		smsMsg := AlertMessage{SMS: "checkmeup: X is DOWN"}
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, smsMsg)
		if sent {
			t.Fatal("want no delivery with Twilio unconfigured in this test")
		}

		updated, err := queries.GetNotificationChannel(context.Background(), db.GetNotificationChannelParams{ID: channel.ID, OrgID: org.ID})
		if err != nil {
			t.Fatalf("get channel: %v", err)
		}
		if updated.LastDeliveryStatus.String != "failed" {
			t.Fatalf("want last_delivery_status failed, got %q", updated.LastDeliveryStatus.String)
		}
		if updated.LastDeliveryDetail.String != "timeout / connection error" {
			t.Fatalf("want the delivery to fail at the Twilio call itself (not quota), got detail %q", updated.LastDeliveryDetail.String)
		}
	})

	t.Run("sms channel on the Hobby plan is skipped for quota exhaustion without ever reaching Twilio", func(t *testing.T) {
		org := testOrg(t, queries, pool) // default plan: Hobby, 0 sms credits (ADR billing)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{"phone_number": "+15005550006"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		smsMsg := AlertMessage{SMS: "checkmeup: X is DOWN"}
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, smsMsg)
		if sent {
			t.Fatal("want no delivery on a 0-credit plan")
		}

		updated, err := queries.GetNotificationChannel(context.Background(), db.GetNotificationChannelParams{ID: channel.ID, OrgID: org.ID})
		if err != nil {
			t.Fatalf("get channel: %v", err)
		}
		if updated.LastDeliveryDetail.String != "sms credit quota exhausted" {
			t.Fatalf("want detail \"sms credit quota exhausted\", got %q", updated.LastDeliveryDetail.String)
		}
	})

	t.Run("sms send within the monthly quota consumes exactly one credit", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		upgradeOrgPlan(t, queries, org.ID, db.PlanSolo) // 10 credits/month
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{"phone_number": "+15005550006"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		smsMsg := AlertMessage{SMS: "checkmeup: X is DOWN"}
		DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, smsMsg)

		info, err := queries.GetOrgBillingInfo(context.Background(), org.ID)
		if err != nil {
			t.Fatalf("get billing info: %v", err)
		}
		if info.SmsCreditsUsedThisMonth != 1 {
			t.Fatalf("want 1 credit consumed, got %d", info.SmsCreditsUsedThisMonth)
		}
	})

	t.Run("sms channel with no configured phone number does not count as delivered", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		smsMsg := AlertMessage{SMS: "checkmeup: X is DOWN"}
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, smsMsg)
		if sent {
			t.Fatal("want no delivery when the channel has no configured phone number")
		}
	})

	t.Run("every attached channel failing falls back to org user email (generalized ADR billing fallback)", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		testUser(t, queries, org.ID)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{"phone_number": "+15005550006"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)

		smsMsg := AlertMessage{SMS: "checkmeup: X is DOWN", EmailSubject: "down", EmailHTML: "<p>down</p>"}
		sent := DispatchAlert(context.Background(), n, org.ID, MonitorRef{Type: "cron", ID: monitorID}, smsMsg)
		if !sent {
			t.Fatal("want the email fallback to count as delivered when the only attached channel (sms) fails")
		}
	})

	t.Run("a Twilio rejection is recorded on the channel with Twilio's message", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": "The 'To' number +9721212121212 is not a valid phone number."})
		}))
		defer srv.Close()
		twilioN := n
		twilioN.SMS = twilio.NewClientWithBaseURL(srv.URL, srv.Client())

		org := testOrg(t, queries, pool)
		upgradeOrgPlan(t, queries, org.ID, db.PlanSolo)
		monitorID := uuid.New()
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{"phone_number": "+9721212121212"})
		attachNotificationChannel(t, queries, channel.ID, "cron", monitorID)
		DispatchAlert(context.Background(), twilioN, org.ID, MonitorRef{Type: "cron", ID: monitorID}, AlertMessage{SMS: "checkmeup: X is DOWN"})

		got, err := queries.GetNotificationChannel(context.Background(), db.GetNotificationChannelParams{ID: channel.ID, OrgID: org.ID})
		if err != nil {
			t.Fatalf("get channel: %v", err)
		}
		if want := "400: The 'To' number +9721212121212 is not a valid phone number."; got.LastDeliveryStatus.String != "failed" || got.LastDeliveryDetail.String != want {
			t.Fatalf("last delivery = %q, %q; want failed, %q", got.LastDeliveryStatus.String, got.LastDeliveryDetail.String, want)
		}
	})

	t.Run("an accepted sms keeps the fallback email only when it is the alert's only delivery (ADR alerting)", func(t *testing.T) {
		sids := []string{"SM-only", "SM-second"}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"sid": sids[0]})
			sids = sids[1:]
		}))
		defer srv.Close()
		twilioN := n
		twilioN.SMS = twilio.NewClientWithBaseURL(srv.URL, srv.Client())
		smsMsg := AlertMessage{SMS: "checkmeup: X is DOWN", EmailSubject: "down", EmailHTML: "<p>down</p>"}

		org := testOrg(t, queries, pool)
		upgradeOrgPlan(t, queries, org.ID, db.PlanSolo)
		onlyMonitor := uuid.New()
		attachNotificationChannel(t, queries, testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{"phone_number": "+15005550006"}).ID, "cron", onlyMonitor)
		DispatchAlert(context.Background(), twilioN, org.ID, MonitorRef{Type: "cron", ID: onlyMonitor}, smsMsg)

		// An email channel is attached after the sms one, but delivers first.
		secondMonitor := uuid.New()
		attachNotificationChannel(t, queries, testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{"phone_number": "+15005550007"}).ID, "cron", secondMonitor)
		attachNotificationChannel(t, queries, testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeEmail, map[string]string{"email": "ops@example.com"}).ID, "cron", secondMonitor)
		DispatchAlert(context.Background(), twilioN, org.ID, MonitorRef{Type: "cron", ID: secondMonitor}, smsMsg)

		only, err := queries.TakeSMSMessage(context.Background(), "SM-only")
		if err != nil {
			t.Fatalf("take SM-only: %v", err)
		}
		if only.FallbackSubject.String != "down" || only.FallbackHtml.String != "<p>down</p>" {
			t.Fatalf("SM-only fallback = %q / %q, want the alert's email", only.FallbackSubject.String, only.FallbackHtml.String)
		}
		second, err := queries.TakeSMSMessage(context.Background(), "SM-second")
		if err != nil {
			t.Fatalf("take SM-second: %v", err)
		}
		if second.FallbackSubject.Valid {
			t.Fatalf("SM-second fallback = %q, want none: the email channel delivered the alert", second.FallbackSubject.String)
		}
	})

	t.Run("an accepted sms keeps its alert's retry source only when the send is retried", func(t *testing.T) {
		sids := []string{"SM-retried-" + uuid.NewString(), "SM-one-shot-" + uuid.NewString()}
		given := append([]string(nil), sids...)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"sid": given[0]})
			given = given[1:]
		}))
		defer srv.Close()
		twilioN := n
		twilioN.SMS = twilio.NewClientWithBaseURL(srv.URL, srv.Client())
		smsMsg := AlertMessage{SMS: "checkmeup: X is DOWN", EmailSubject: "down", EmailHTML: "<p>down</p>"}

		org := testOrg(t, queries, pool)
		upgradeOrgPlan(t, queries, org.ID, db.PlanSolo)
		monitorID := uuid.New()
		attachNotificationChannel(t, queries, testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{"phone_number": "+15005550006"}).ID, "ssl", monitorID)
		DispatchAlert(context.Background(), twilioN, org.ID, MonitorRef{Type: "ssl", ID: monitorID, Retry: &AlertSource{ID: monitorID, Alert: []byte(`{"EmailSubject": "down"}`)}}, smsMsg)
		DispatchAlert(context.Background(), twilioN, org.ID, MonitorRef{Type: "ssl", ID: monitorID}, smsMsg)

		retried, err := queries.TakeSMSMessage(context.Background(), sids[0])
		if err != nil {
			t.Fatalf("take %s: %v", sids[0], err)
		}
		if retried.MonitorType.String != "ssl" || uuid.UUID(retried.AlertSourceID.Bytes) != monitorID || string(retried.Alert) != `{"EmailSubject": "down"}` {
			t.Fatalf("retried source = %q, %v, %s; want ssl, the monitor, its alert", retried.MonitorType.String, retried.AlertSourceID, retried.Alert)
		}
		oneShot, err := queries.TakeSMSMessage(context.Background(), sids[1])
		if err != nil {
			t.Fatalf("take %s: %v", sids[1], err)
		}
		if oneShot.MonitorType.Valid || oneShot.AlertSourceID.Valid || oneShot.Alert != nil {
			t.Fatalf("one-shot source = %v, %v, %s; want none", oneShot.MonitorType, oneShot.AlertSourceID, oneShot.Alert)
		}
	})
}

func TestHandleSMSStatus(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	n := Notifiers{Queries: queries, Mailer: email.NewSender(""), Logger: testLogger()}
	ctx := context.Background()

	// setup records a sent alert sms; withFallback as when it was the alert's only delivery.
	setup := func(t *testing.T, withFallback bool) (db.NotificationChannel, string) {
		t.Helper()
		org := testOrg(t, queries, pool)
		testUser(t, queries, org.ID)
		c := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeSms, map[string]string{"phone_number": "+15005550006"})
		sid := "SM" + uuid.NewString()
		params := db.InsertSMSMessageParams{Sid: sid, OrgID: org.ID, ChannelID: c.ID}
		if withFallback {
			params.FallbackSubject = pgtype.Text{String: "down", Valid: true}
			params.FallbackHtml = pgtype.Text{String: "<p>down</p>", Valid: true}
		}
		if err := queries.InsertSMSMessage(ctx, params); err != nil {
			t.Fatalf("insert sms message: %v", err)
		}
		return c, sid
	}
	delivery := func(t *testing.T, c db.NotificationChannel) (string, string) {
		t.Helper()
		got, err := queries.GetNotificationChannel(ctx, db.GetNotificationChannelParams{ID: c.ID, OrgID: c.OrgID})
		if err != nil {
			t.Fatalf("get channel: %v", err)
		}
		return got.LastDeliveryStatus.String, got.LastDeliveryDetail.String
	}

	t.Run("undelivered records the failure and emails the org when the sms was the only delivery", func(t *testing.T) {
		c, sid := setup(t, true)
		if !HandleSMSStatus(ctx, n, sid, "undelivered", "30003") {
			t.Fatal("want the fallback email sent")
		}
		if status, detail := delivery(t, c); status != "failed" || detail != "undelivered (error 30003)" {
			t.Fatalf("delivery = %q, %q; want failed, undelivered (error 30003)", status, detail)
		}
	})

	t.Run("failed without a stored fallback records the failure only", func(t *testing.T) {
		c, sid := setup(t, false)
		if HandleSMSStatus(ctx, n, sid, "failed", "") {
			t.Fatal("want no fallback email: another channel delivered the alert")
		}
		if status, detail := delivery(t, c); status != "failed" || detail != "failed" {
			t.Fatalf("delivery = %q, %q; want failed, failed", status, detail)
		}
	})

	t.Run("delivered records success", func(t *testing.T) {
		c, sid := setup(t, true)
		if HandleSMSStatus(ctx, n, sid, "delivered", "") {
			t.Fatal("want no fallback email for a delivered sms")
		}
		if status, detail := delivery(t, c); status != "success" || detail != "delivered" {
			t.Fatalf("delivery = %q, %q; want success, delivered", status, detail)
		}
	})

	t.Run("a non-final status leaves the message for the final one", func(t *testing.T) {
		_, sid := setup(t, true)
		HandleSMSStatus(ctx, n, sid, "sent", "")
		if !HandleSMSStatus(ctx, n, sid, "undelivered", "30005") {
			t.Fatal("want the final status to still act after a non-final one")
		}
	})

	t.Run("only the first final status acts", func(t *testing.T) {
		_, sid := setup(t, true)
		HandleSMSStatus(ctx, n, sid, "undelivered", "30003")
		if HandleSMSStatus(ctx, n, sid, "undelivered", "30003") {
			t.Fatal("want a repeated callback to send no second fallback email")
		}
	})
}

func TestConsumeSMSCredit(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)

	t.Run("blocks once the plan limit is reached, without going negative or over", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		limit := int32(3)
		for i := range limit {
			if _, err := queries.ConsumeSMSCredit(context.Background(), db.ConsumeSMSCreditParams{ID: org.ID, CreditCost: 1, CreditLimit: limit}); err != nil {
				t.Fatalf("credit %d: want success, got %v", i+1, err)
			}
		}
		if _, err := queries.ConsumeSMSCredit(context.Background(), db.ConsumeSMSCreditParams{ID: org.ID, CreditCost: 1, CreditLimit: limit}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("want pgx.ErrNoRows once the limit is reached, got %v", err)
		}

		info, err := queries.GetOrgBillingInfo(context.Background(), org.ID)
		if err != nil {
			t.Fatalf("get billing info: %v", err)
		}
		if info.SmsCreditsUsedThisMonth != limit {
			t.Fatalf("want used stuck at %d, got %d", limit, info.SmsCreditsUsedThisMonth)
		}
	})

	t.Run("a limit of 0 blocks every send (Hobby plan)", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		if _, err := queries.ConsumeSMSCredit(context.Background(), db.ConsumeSMSCreditParams{ID: org.ID, CreditCost: 1, CreditLimit: 0}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("want pgx.ErrNoRows for a 0 credit limit, got %v", err)
		}
	})

	t.Run("lazily resets once the reset date has passed", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		limit := int32(2)
		for range limit {
			if _, err := queries.ConsumeSMSCredit(context.Background(), db.ConsumeSMSCreditParams{ID: org.ID, CreditCost: 1, CreditLimit: limit}); err != nil {
				t.Fatalf("want success while under the limit, got %v", err)
			}
		}
		if _, err := queries.ConsumeSMSCredit(context.Background(), db.ConsumeSMSCreditParams{ID: org.ID, CreditCost: 1, CreditLimit: limit}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("want the limit reached before the reset, got %v", err)
		}

		// Simulate the reset date having passed (no dedicated query for
		// this — it's not something production code ever sets directly).
		if _, err := pool.Exec(context.Background(), "UPDATE orgs SET sms_credits_reset_at = CURRENT_DATE - 1 WHERE id = $1", org.ID); err != nil {
			t.Fatalf("force reset date: %v", err)
		}

		used, err := queries.ConsumeSMSCredit(context.Background(), db.ConsumeSMSCreditParams{ID: org.ID, CreditCost: 1, CreditLimit: limit})
		if err != nil {
			t.Fatalf("want success after the reset date passes, got %v", err)
		}
		if used != 1 {
			t.Fatalf("want usage reset to 1 (this send), got %d", used)
		}

		info, err := queries.GetOrgBillingInfo(context.Background(), org.ID)
		if err != nil {
			t.Fatalf("get billing info: %v", err)
		}
		if !info.SmsCreditsResetAt.Valid || !info.SmsCreditsResetAt.Time.After(time.Now()) {
			t.Fatalf("want a fresh future reset date, got %+v", info.SmsCreditsResetAt)
		}
	})
}

func TestBuildAlert_RendersOneTextIntoEveryChannel(t *testing.T) {
	msg := buildAlert(alertText{
		Event: "down", MonitorType: "uptime", Name: "Site",
		Icon: "🔴", Headline: " is down",
		Details: []string{codeLine("URL", "https://ex.com"), "Reason: HTTP 500"},
		Subject: "DOWN: Site",
		Reason:  "HTTP 500",
		SMS:     "Site is DOWN (HTTP 500)",
	})
	if want := "🔴 <b>Site</b> is down\n\nURL: <code>https://ex.com</code>\nReason: HTTP 500"; msg.Telegram != want {
		t.Errorf("Telegram = %q, want %q", msg.Telegram, want)
	}
	if want := "<p>🔴 <b>Site</b> is down</p><p>URL: <code>https://ex.com</code><br>Reason: HTTP 500</p>"; msg.EmailHTML != want {
		t.Errorf("EmailHTML = %q, want %q", msg.EmailHTML, want)
	}
	if msg.EmailSubject != "DOWN: Site" {
		t.Errorf("EmailSubject = %q, want %q", msg.EmailSubject, "DOWN: Site")
	}
	if msg.Webhook.EventType != "down" || msg.Webhook.Reason != "HTTP 500" || msg.Webhook.MonitorType != "uptime" {
		t.Errorf("Webhook = %+v, want a down uptime event with reason HTTP 500", msg.Webhook)
	}
	if msg.SMS != "Checkmeup: Site is DOWN (HTTP 500)" {
		t.Errorf("SMS = %q, want %q", msg.SMS, "Checkmeup: Site is DOWN (HTTP 500)")
	}

	recovery := backUpAlert("port", "DB", "1h 2m", codeLine("Host", "db:5432"))
	if recovery.Webhook.EventType != "recovery" || recovery.Webhook.DowntimeDuration != "1h 2m" {
		t.Errorf("recovery Webhook = %+v, want a recovery event with downtime 1h 2m", recovery.Webhook)
	}
	if recovery.EmailSubject != "DB recovered" {
		t.Errorf("recovery EmailSubject = %q, want %q", recovery.EmailSubject, "DB recovered")
	}
}

func TestFormatDuration(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{45 * time.Second, "45s"},
		{90 * time.Second, "1m 30s"},
		{61 * time.Minute, "1h 1m"},
		{0, "0s"},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			if got := FormatDuration(tc.in); got != tc.want {
				t.Fatalf("FormatDuration(%v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// ADR alerting keeps SMS plain ASCII: one character outside GSM-7, such as
// the em dash the other channels' reason carries, halves the segment and
// doubles the cost.
func TestBuildOverdueAlert_SMSIsPlainASCII(t *testing.T) {
	past := pgtype.Timestamptz{Time: time.Now().Add(-10 * time.Minute), Valid: true}
	msg := buildOverdueAlert(db.CronMonitor{Name: "nightly-backup", Schedule: "0 3 * * *", NextPingAt: past})

	if !strings.HasPrefix(msg.SMS, "Checkmeup: nightly-backup is DOWN (missed its ping - expected at ") {
		t.Fatalf("SMS = %q, want the reason with a hyphen", msg.SMS)
	}
	for _, r := range msg.SMS {
		if r > 127 {
			t.Fatalf("SMS = %q has the non-ASCII %q", msg.SMS, r)
		}
	}
	if !strings.Contains(msg.Webhook.Reason, "missed its ping — expected at ") {
		t.Fatalf("webhook reason = %q, want it unchanged", msg.Webhook.Reason)
	}
}

func TestTruncateSMS(t *testing.T) {
	t.Run("short message passes through unchanged", func(t *testing.T) {
		if got := TruncateSMS("checkmeup: X is DOWN"); got != "checkmeup: X is DOWN" {
			t.Fatalf("want unchanged, got %q", got)
		}
	})

	// Three dots, not the "…" character: SMS stays plain ASCII (ADR alerting).
	t.Run("message over 160 chars is truncated with three dots", func(t *testing.T) {
		long := strings.Repeat("a", 200)
		got := TruncateSMS(long)
		if len([]rune(got)) != smsSegmentLimit {
			t.Fatalf("want length %d, got %d", smsSegmentLimit, len([]rune(got)))
		}
		if !strings.HasSuffix(got, strings.Repeat("a", 157)+"...") {
			t.Fatalf("want truncated message to end with three dots, got %q", got)
		}
	})

	t.Run("multi-byte characters are cut by rune, not by byte", func(t *testing.T) {
		long := strings.Repeat("é", 200) // é is 2 bytes in UTF-8, 1 rune
		got := TruncateSMS(long)
		for _, r := range got {
			if r != 'é' && r != '.' {
				t.Fatalf("want only é or the dots, got a mangled rune %q in %q", r, got)
			}
		}
	})
}

// ─── checkOverdue (cron) ───────────────────────────────────────────────────

func TestCheckOverdue(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	tg := telegram.NewClient("")
	mailer := email.NewSender("")
	wh := webhook.NewClient()
	logger := testLogger()
	n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, Logger: logger}

	t.Run("marks an overdue monitor down, opens an incident, and delivers an alert", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeEmail, map[string]string{"email": "a@b.com"})
		attachNotificationChannel(t, queries, channel.ID, "cron", mon.ID)
		mustExecWorker(t, pool, "UPDATE cron_monitors SET status = 'up', next_ping_at = NOW() - INTERVAL '1 hour' WHERE id = $1", mon.ID)

		checkOverdue(context.Background(), n)
		WaitForAlerts()

		if status := getCronStatus(t, pool, mon.ID); status != "down" {
			t.Fatalf("want status down, got %q", status)
		}
		var alertCount int32
		var resolvedAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(),
			"SELECT alert_count, resolved_at FROM cron_incidents WHERE monitor_id = $1", mon.ID,
		).Scan(&alertCount, &resolvedAt); err != nil {
			t.Fatalf("query incident: %v", err)
		}
		if resolvedAt.Valid {
			t.Fatal("want a freshly opened, unresolved incident")
		}
		if alertCount != 1 {
			t.Fatalf("want alert_count 1 (delivered via the email channel), got %d", alertCount)
		}
	})

	t.Run("an incident still opens when alerts are disabled, but no alert is sent", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		mustExecWorker(t, pool, "UPDATE cron_monitors SET status = 'up', next_ping_at = NOW() - INTERVAL '1 hour', alerts_enabled = false WHERE id = $1", mon.ID)

		checkOverdue(context.Background(), n)
		WaitForAlerts()

		if status := getCronStatus(t, pool, mon.ID); status != "down" {
			t.Fatalf("want status down, got %q", status)
		}
		var alertCount int32
		if err := pool.QueryRow(context.Background(), "SELECT alert_count FROM cron_incidents WHERE monitor_id = $1", mon.ID).Scan(&alertCount); err != nil {
			t.Fatalf("query incident: %v", err)
		}
		if alertCount != 0 {
			t.Fatalf("want no alert sent with alerts disabled, got alert_count %d", alertCount)
		}
	})

	t.Run("a monitor under an active maintenance window is excluded", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		mustExecWorker(t, pool, "UPDATE cron_monitors SET status = 'up', next_ping_at = NOW() - INTERVAL '1 hour' WHERE id = $1", mon.ID)

		var windowID uuid.UUID
		if err := pool.QueryRow(context.Background(),
			"INSERT INTO maintenance_windows (org_id, title, message, starts_at) VALUES ($1, 'Scheduled', '', NOW() - INTERVAL '1 minute') RETURNING id",
			org.ID,
		).Scan(&windowID); err != nil {
			t.Fatalf("seed maintenance window: %v", err)
		}
		mustExecWorker(t, pool, "INSERT INTO maintenance_window_monitors (window_id, monitor_type, monitor_id) VALUES ($1, 'cron', $2)", windowID, mon.ID)

		checkOverdue(context.Background(), n)
		WaitForAlerts()

		if status := getCronStatus(t, pool, mon.ID); status != "up" {
			t.Fatalf("want status to remain up under maintenance, got %q", status)
		}
		var incidentCount int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM cron_incidents WHERE monitor_id = $1", mon.ID).Scan(&incidentCount); err != nil {
			t.Fatalf("count incidents: %v", err)
		}
		if incidentCount != 0 {
			t.Fatalf("want no incident opened under maintenance, got %d", incidentCount)
		}
	})

	// PRD zombie-job-detection: a run that started since the last completion
	// ping, on a monitor with a max duration, is running, not missed; past the
	// max duration the stuck-run check takes the monitor down instead.
	for _, tc := range []struct {
		name        string
		maxDuration any // nil: max_duration_mins unset
		lastPingAgo time.Duration
		runStartAgo time.Duration
		wantStatus  string
	}{
		{"an open run within max_duration_mins holds the missed-ping alert", 120, 25 * time.Hour, 65 * time.Minute, "up"},
		{"an open run past max_duration_mins holds it too, for the stuck-run check", 120, 25 * time.Hour, 3 * time.Hour, "up"},
		{"an open run that started before the last ping doesn't hold it", 120, 30 * time.Minute, 60 * time.Minute, "down"},
		{"without max_duration_mins an open run doesn't hold it", nil, 25 * time.Hour, 65 * time.Minute, "down"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg(t, queries, pool)
			mon := testCronMonitor(t, queries, org.ID, "0 0 * * *")
			mustExecWorker(t, pool,
				"UPDATE cron_monitors SET status = 'up', next_ping_at = NOW() - INTERVAL '5 minutes', last_ping_at = $2, max_duration_mins = $3 WHERE id = $1",
				mon.ID, time.Now().Add(-tc.lastPingAgo), tc.maxDuration)
			testCronRun(t, pool, mon.ID, time.Now().Add(-tc.runStartAgo), false)

			checkOverdue(context.Background(), n)
			WaitForAlerts()

			if status := getCronStatus(t, pool, mon.ID); status != tc.wantStatus {
				t.Fatalf("want status %q, got %q", tc.wantStatus, status)
			}
		})
	}

	t.Run("a monitor that isn't overdue is left alone", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		// Freshly created: status 'waiting', not 'up' — never selected by
		// ListOverdueCronMonitors regardless of next_ping_at.
		checkOverdue(context.Background(), n)
		WaitForAlerts()
		if status := getCronStatus(t, pool, mon.ID); status != "waiting" {
			t.Fatalf("want status unchanged (waiting), got %q", status)
		}
	})
	cronRow := func(t *testing.T, id uuid.UUID) (status string, failures int32, nextPing time.Time) {
		t.Helper()
		if err := pool.QueryRow(context.Background(),
			"SELECT status, consecutive_failures, next_ping_at FROM cron_monitors WHERE id = $1", id,
		).Scan(&status, &failures, &nextPing); err != nil {
			t.Fatalf("read cron monitor: %v", err)
		}
		return
	}

	t.Run("the alert filter skips missed runs, not ticks", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		mustExecWorker(t, pool, "UPDATE cron_monitors SET status = 'up', next_ping_at = NOW() - INTERVAL '1 minute', grace_period_mins = 5, alert_after_n_failures = 1 WHERE id = $1", mon.ID)

		before := time.Now()
		checkOverdue(context.Background(), n)
		WaitForAlerts()
		status, failures, nextPing := cronRow(t, mon.ID)
		if status != "up" || failures != 1 {
			t.Fatalf("after the first missed run: want up with 1 failure, got %q with %d", status, failures)
		}
		// Expected at its next run plus the grace period, as a ping now would set it.
		if want := before.Add(time.Hour + 5*time.Minute); nextPing.Before(want.Add(-time.Minute)) || nextPing.After(want.Add(time.Minute)) {
			t.Fatalf("want the next ping expected about %v, got %v", want, nextPing)
		}

		// The next tick, 30 seconds on, finds no new missed run.
		checkOverdue(context.Background(), n)
		WaitForAlerts()
		if status, failures, _ := cronRow(t, mon.ID); status != "up" || failures != 1 {
			t.Fatalf("on the next tick: want still up with 1 failure, got %q with %d", status, failures)
		}

		forceDueNow(t, pool, "cron_monitors", mon.ID)
		mustExecWorker(t, pool, "UPDATE cron_monitors SET next_ping_at = NOW() - INTERVAL '1 second' WHERE id = $1", mon.ID)
		checkOverdue(context.Background(), n)
		WaitForAlerts()
		if status, _, _ := cronRow(t, mon.ID); status != "down" {
			t.Fatalf("after the second missed run: want down, got %q", status)
		}
	})

	t.Run("a ping after the worker read the monitor as overdue wins", func(t *testing.T) {
		for _, skip := range []int32{0, 1} {
			org := testOrg(t, queries, pool)
			mon := testCronMonitor(t, queries, org.ID, "every 1h")
			sent := webhookRecorder(t, queries, org.ID, "cron", mon.ID)
			mustExecWorker(t, pool, "UPDATE cron_monitors SET status = 'up', next_ping_at = NOW() - INTERVAL '1 minute', alert_after_n_failures = $2 WHERE id = $1", mon.ID, skip)
			stale, err := queries.GetCronMonitor(context.Background(), db.GetCronMonitorParams{ID: mon.ID, OrgID: org.ID})
			if err != nil {
				t.Fatalf("read monitor: %v", err)
			}
			pinged := time.Now().Add(2 * time.Hour).Truncate(time.Second)
			mustExecWorker(t, pool, "UPDATE cron_monitors SET next_ping_at = $2, consecutive_failures = 0 WHERE id = $1", mon.ID, pinged)

			local := n
			local.Webhook = webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
			processOverdueMonitor(context.Background(), local, stale)
			WaitForAlerts()
			status, failures, nextPing := cronRow(t, mon.ID)
			if status != "up" || failures != 0 || !nextPing.Equal(pinged) {
				t.Fatalf("skip %d: want up, 0 failures, next ping %v as the ping set them; got %q, %d, %v", skip, pinged, status, failures, nextPing)
			}
			if open := openIncidents(t, pool, "cron_incidents", mon.ID); open != 0 || sent() != 0 {
				t.Fatalf("skip %d: want no incident and no alert, got %d open and %d sent", skip, open, sent())
			}
		}
	})

	t.Run("one alert sent to several channels counts once against the per-incident cap", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		emailChannel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeEmail, map[string]string{"email": "a@b.com"})
		attachNotificationChannel(t, queries, emailChannel.ID, "cron", mon.ID)
		webhookEvents := webhookRecorder(t, queries, org.ID, "cron", mon.ID)
		mustExecWorker(t, pool, "UPDATE cron_monitors SET status = 'up', next_ping_at = NOW() - INTERVAL '1 hour' WHERE id = $1", mon.ID)

		local := n
		local.Webhook = webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
		checkOverdue(context.Background(), local)
		WaitForAlerts()

		if got := webhookEvents(); got != 1 {
			t.Fatalf("want the alert delivered to the webhook channel too, got %d events", got)
		}
		var alertCount int32
		if err := pool.QueryRow(context.Background(), "SELECT alert_count FROM cron_incidents WHERE monitor_id = $1", mon.ID).Scan(&alertCount); err != nil {
			t.Fatalf("query incident: %v", err)
		}
		if alertCount != 1 {
			t.Fatalf("want alert_count 1 for one alert on two channels, got %d", alertCount)
		}
	})
}

// ─── checkStuckCronRuns (PRD zombie-job-detection) ───────────────────────────────────

// testCronRun inserts a cron_runs row directly with a controllable
// started_at (CreateCronRun always defaults started_at to NOW(), which
// can't express "started 2 hours ago" for these tests).
func testCronRun(t *testing.T, pool *pgxpool.Pool, monitorID uuid.UUID, startedAt time.Time, alerted bool) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	var alertedAt any
	if alerted {
		alertedAt = time.Now()
	}
	if err := pool.QueryRow(context.Background(),
		"INSERT INTO cron_runs (monitor_id, started_at, alerted_at) VALUES ($1, $2, $3) RETURNING id",
		monitorID, startedAt, alertedAt,
	).Scan(&id); err != nil {
		t.Fatalf("seed cron run: %v", err)
	}
	return id
}

func TestCheckStuckCronRuns(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	tg := telegram.NewClient("")
	mailer := email.NewSender("")
	// Same unguarded-client reasoning as TestCheckOverdue's webhook subtest —
	// these POST to a local httptest server, which webhook.NewClient's SSRF
	// protections (loopback blocked) would refuse to dial.
	wh := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
	logger := testLogger()
	n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, Logger: logger}

	t.Run("a paused monitor's stuck run alerts only once the monitor is resumed", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		sent := webhookRecorder(t, queries, org.ID, "cron", mon.ID)
		mustExecWorker(t, pool, "UPDATE cron_monitors SET max_duration_mins = 30, status = 'paused' WHERE id = $1", mon.ID)
		testCronRun(t, pool, mon.ID, time.Now().Add(-2*time.Hour), false)

		checkStuckCronRuns(context.Background(), n)
		WaitForAlerts()
		if sent() != 0 {
			t.Fatalf("want no stuck-run alert while paused, got %d", sent())
		}

		mustExecWorker(t, pool, "UPDATE cron_monitors SET status = 'up' WHERE id = $1", mon.ID)
		checkStuckCronRuns(context.Background(), n)
		WaitForAlerts()
		if sent() != 1 {
			t.Fatalf("want the stuck-run alert once resumed, got %d", sent())
		}
	})

	t.Run("alerts once on a run that exceeded max_duration_mins, then marks it alerted", func(t *testing.T) {
		var gotEvent webhook.Event
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotEvent)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		mustExecWorker(t, pool, "UPDATE cron_monitors SET max_duration_mins = 30 WHERE id = $1", mon.ID)
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": srv.URL})
		attachNotificationChannel(t, queries, channel.ID, "cron", mon.ID)
		testCronRun(t, pool, mon.ID, time.Now().Add(-2*time.Hour), false)

		checkStuckCronRuns(context.Background(), n)
		WaitForAlerts()

		if gotEvent.EventType != "down" {
			t.Fatalf("want a down-style stuck-run alert, got %+v", gotEvent)
		}
		if !strings.Contains(gotEvent.Reason, "stuck") {
			t.Fatalf("want reason to mention 'stuck' (distinct from a missed-ping alert), got %q", gotEvent.Reason)
		}

		var alertedAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(), "SELECT alerted_at FROM cron_runs WHERE monitor_id = $1", mon.ID).Scan(&alertedAt); err != nil {
			t.Fatalf("query run: %v", err)
		}
		if !alertedAt.Valid {
			t.Fatal("want alerted_at set after firing")
		}
	})

	t.Run("does not re-alert a run that was already flagged", func(t *testing.T) {
		var callCount int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount++
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		mustExecWorker(t, pool, "UPDATE cron_monitors SET max_duration_mins = 30 WHERE id = $1", mon.ID)
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": srv.URL})
		attachNotificationChannel(t, queries, channel.ID, "cron", mon.ID)
		testCronRun(t, pool, mon.ID, time.Now().Add(-2*time.Hour), true) // already alerted

		checkStuckCronRuns(context.Background(), n)
		WaitForAlerts()

		if callCount != 0 {
			t.Fatalf("want no alert for a run already flagged, got %d calls", callCount)
		}
	})

	t.Run("a monitor without max_duration_mins set is never selected", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h") // max_duration_mins left NULL
		testCronRun(t, pool, mon.ID, time.Now().Add(-2*time.Hour), false)

		checkStuckCronRuns(context.Background(), n)
		WaitForAlerts()

		var alertedAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(), "SELECT alerted_at FROM cron_runs WHERE monitor_id = $1", mon.ID).Scan(&alertedAt); err != nil {
			t.Fatalf("query run: %v", err)
		}
		if alertedAt.Valid {
			t.Fatal("want alerted_at to stay unset when max_duration_mins is disabled")
		}
	})

	t.Run("a run still within its max_duration_mins budget is left alone", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		mustExecWorker(t, pool, "UPDATE cron_monitors SET max_duration_mins = 30 WHERE id = $1", mon.ID)
		testCronRun(t, pool, mon.ID, time.Now(), false)

		checkStuckCronRuns(context.Background(), n)
		WaitForAlerts()

		var alertedAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(), "SELECT alerted_at FROM cron_runs WHERE monitor_id = $1", mon.ID).Scan(&alertedAt); err != nil {
			t.Fatalf("query run: %v", err)
		}
		if alertedAt.Valid {
			t.Fatal("want alerted_at to stay unset for a run still within budget")
		}
	})

	t.Run("a monitor under an active maintenance window is excluded", func(t *testing.T) {
		var callCount int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount++
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		mustExecWorker(t, pool, "UPDATE cron_monitors SET max_duration_mins = 30 WHERE id = $1", mon.ID)
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": srv.URL})
		attachNotificationChannel(t, queries, channel.ID, "cron", mon.ID)
		testCronRun(t, pool, mon.ID, time.Now().Add(-2*time.Hour), false)

		var windowID uuid.UUID
		if err := pool.QueryRow(context.Background(),
			"INSERT INTO maintenance_windows (org_id, title, message, starts_at) VALUES ($1, 'Scheduled', '', NOW() - INTERVAL '1 minute') RETURNING id",
			org.ID,
		).Scan(&windowID); err != nil {
			t.Fatalf("seed maintenance window: %v", err)
		}
		mustExecWorker(t, pool, "INSERT INTO maintenance_window_monitors (window_id, monitor_type, monitor_id) VALUES ($1, 'cron', $2)", windowID, mon.ID)

		checkStuckCronRuns(context.Background(), n)
		WaitForAlerts()

		if callCount != 0 {
			t.Fatalf("want no alert under an active maintenance window, got %d calls", callCount)
		}
	})

	t.Run("a stuck run marks an up monitor down and opens its incident, with one alert", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "0 0 * * *")
		// Not overdue yet: a run can pass its max duration before the grace ends.
		mustExecWorker(t, pool, "UPDATE cron_monitors SET status = 'up', max_duration_mins = 30, next_ping_at = NOW() + INTERVAL '1 hour' WHERE id = $1", mon.ID)
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": srv.URL})
		attachNotificationChannel(t, queries, channel.ID, "cron", mon.ID)
		testCronRun(t, pool, mon.ID, time.Now().Add(-2*time.Hour), false)

		checkStuckCronRuns(context.Background(), n)
		WaitForAlerts()

		if status := getCronStatus(t, pool, mon.ID); status != "down" {
			t.Fatalf("want status down, got %q", status)
		}
		var alertCount int32
		if err := pool.QueryRow(context.Background(),
			"SELECT alert_count FROM cron_incidents WHERE monitor_id = $1 AND resolved_at IS NULL", mon.ID,
		).Scan(&alertCount); err != nil {
			t.Fatalf("want one open incident: %v", err)
		}
		if alertCount != 1 || calls.Load() != 1 {
			t.Fatalf("want one alert sent and counted, got %d sent, alert_count %d", calls.Load(), alertCount)
		}
	})

	t.Run("alerts_enabled=false still marks the run alerted (so it isn't re-evaluated) but sends no alert", func(t *testing.T) {
		var callCount int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount++
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		mustExecWorker(t, pool, "UPDATE cron_monitors SET max_duration_mins = 30, alerts_enabled = false WHERE id = $1", mon.ID)
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": srv.URL})
		attachNotificationChannel(t, queries, channel.ID, "cron", mon.ID)
		testCronRun(t, pool, mon.ID, time.Now().Add(-2*time.Hour), false)

		checkStuckCronRuns(context.Background(), n)
		WaitForAlerts()

		if callCount != 0 {
			t.Fatalf("want no alert with alerts disabled, got %d calls", callCount)
		}
		var alertedAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(), "SELECT alerted_at FROM cron_runs WHERE monitor_id = $1", mon.ID).Scan(&alertedAt); err != nil {
			t.Fatalf("query run: %v", err)
		}
		if !alertedAt.Valid {
			t.Fatal("want alerted_at set even with alerts disabled, matching processOverdueMonitor's pattern")
		}
	})
}

// ─── checkUptimeMonitors / checkOneUptimeMonitor ──────────────────────────

func TestCheckUptimeMonitors(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	tg := telegram.NewClient("")
	mailer := email.NewSender("")
	// The recovery-webhook subtest below POSTs to a local httptest server,
	// which NewClient's SSRF protections (loopback blocked) would refuse to
	// dial — not exercised here, see webhook_test.go.
	wh := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
	logger := testLogger()
	n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, Logger: logger, HTTPClient: &http.Client{Timeout: 10 * time.Second}}

	t.Run("escalates to down after two consecutive failures, then recovers", func(t *testing.T) {
		var up atomic.Bool
		up.Store(false)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if up.Load() {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		// Use AlertAfterNFailures=1 to test "skip first failure, alert on second" behavior.
		mon, err := queries.CreateUptimeMonitor(context.Background(), db.CreateUptimeMonitorParams{
			OrgID: org.ID, Name: "Uptime monitor", Url: srv.URL, IntervalMins: 10,
			MaxAlertsPerIncident: 3, AlertAfterNFailures: 1,
			KeywordMode: db.KeywordModeContains, JsonAssertions: []byte("[]"),
			MaxResponseTimeMs: 10000, HttpMethod: db.HttpMethodGET, AcceptedStatusCodes: []int32{200},
		})
		if err != nil {
			t.Fatalf("create uptime monitor: %v", err)
		}
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeEmail, map[string]string{"email": "a@b.com"})
		attachNotificationChannel(t, queries, channel.ID, "uptime", mon.ID)

		// A first failure is only rechecked; the recheck failing is the first failure counted.
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		// First counted failure: alert_after_n_failures=1 suppresses the alert.
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		if status, failures := getUptimeRow(t, pool, mon.ID); status == "down" || failures != 1 {
			t.Fatalf("after 1st failure: want not-down with 1 consecutive failure, got status=%q failures=%d", status, failures)
		}

		// Second consecutive failure: trips down, opens an incident, alerts.
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		status, failures := getUptimeRow(t, pool, mon.ID)
		if status != "down" || failures != 2 {
			t.Fatalf("after 2nd failure: want down with 2 consecutive failures, got status=%q failures=%d", status, failures)
		}
		var alertCount int32
		var resolvedAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(),
			"SELECT alert_count, resolved_at FROM uptime_incidents WHERE monitor_id = $1", mon.ID,
		).Scan(&alertCount, &resolvedAt); err != nil {
			t.Fatalf("query incident: %v", err)
		}
		if resolvedAt.Valid {
			t.Fatal("want an unresolved incident after going down")
		}
		if alertCount != 1 {
			t.Fatalf("want 1 alert delivered, got %d", alertCount)
		}

		// Recovery: status flips back, consecutive_failures resets, incident resolves.
		up.Store(true)
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		status, failures = getUptimeRow(t, pool, mon.ID)
		if status != "up" || failures != 0 {
			t.Fatalf("after recovery: want up with 0 consecutive failures, got status=%q failures=%d", status, failures)
		}
		if err := pool.QueryRow(context.Background(),
			"SELECT resolved_at FROM uptime_incidents WHERE monitor_id = $1", mon.ID,
		).Scan(&resolvedAt); err != nil {
			t.Fatalf("query incident: %v", err)
		}
		if !resolvedAt.Valid {
			t.Fatal("want the incident resolved after recovery")
		}
	})

	t.Run("a failure that passes its recheck sends nothing and stays up", func(t *testing.T) {
		var up atomic.Bool
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if up.Load() {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
		}))
		defer target.Close()

		org := testOrg(t, queries, pool)
		mon := testUptimeMonitor(t, queries, org.ID, target.URL)
		sent := webhookRecorder(t, queries, org.ID, "uptime", mon.ID)

		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		if status, failures := getUptimeRow(t, pool, mon.ID); status == "down" || failures != 0 {
			t.Fatalf("after an unconfirmed failure: want not-down with 0 failures, got status=%q failures=%d", status, failures)
		}
		var recheckIn float64
		if err := pool.QueryRow(context.Background(),
			"SELECT EXTRACT(EPOCH FROM next_check_at - last_checked_at) FROM uptime_monitors WHERE id = $1", mon.ID,
		).Scan(&recheckIn); err != nil {
			t.Fatalf("query next check: %v", err)
		}
		if recheckIn < 29 || recheckIn > 31 {
			t.Fatalf("want the recheck due 30 s after the failure, got %.0f s", recheckIn)
		}

		up.Store(true)
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		if status, failures := getUptimeRow(t, pool, mon.ID); status != "up" || failures != 0 {
			t.Fatalf("after a passing recheck: want up with 0 failures, got status=%q failures=%d", status, failures)
		}
		if got := sent(); got != 0 {
			t.Fatalf("want no alert for a failure its recheck didn't confirm, got %d", got)
		}
		var checks int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM uptime_checks WHERE monitor_id = $1", mon.ID).Scan(&checks); err != nil {
			t.Fatalf("count checks: %v", err)
		}
		if checks != 2 {
			t.Fatalf("want both checks in the history, got %d", checks)
		}
	})

	t.Run("a failure its recheck confirms marks the monitor down and alerts", func(t *testing.T) {
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer target.Close()

		org := testOrg(t, queries, pool)
		mon := testUptimeMonitor(t, queries, org.ID, target.URL)
		sent := webhookRecorder(t, queries, org.ID, "uptime", mon.ID)

		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		if status, failures := getUptimeRow(t, pool, mon.ID); status != "down" || failures != 1 {
			t.Fatalf("after a confirmed failure: want down with 1 failure, got status=%q failures=%d", status, failures)
		}
		if got := sent(); got != 1 {
			t.Fatalf("want 1 down alert, got %d", got)
		}
	})

	t.Run("with alerts disabled, goes down and recovers without sending anything", func(t *testing.T) {
		var up atomic.Bool
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if up.Load() {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
		}))
		defer target.Close()

		org := testOrg(t, queries, pool)
		mon := testUptimeMonitor(t, queries, org.ID, target.URL)
		disableAlerts(t, pool, "uptime_monitors", mon.ID)
		sent := webhookRecorder(t, queries, org.ID, "uptime", mon.ID)

		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		if status, _ := getUptimeRow(t, pool, mon.ID); status != "down" {
			t.Fatalf("want down after a failed check and its recheck, got %q", status)
		}
		up.Store(true)
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		if status, _ := getUptimeRow(t, pool, mon.ID); status != "up" {
			t.Fatalf("want up after recovery, got %q", status)
		}
		if got := sent(); got != 0 {
			t.Fatalf("want no alerts with alerts disabled, got %d", got)
		}
	})

	t.Run("delivers a recovery webhook event with a non-zero downtime duration", func(t *testing.T) {
		var up atomic.Bool
		up.Store(false)
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if up.Load() {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
		}))
		defer target.Close()

		var gotEvents []webhook.Event
		hookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var e webhook.Event
			_ = json.NewDecoder(r.Body).Decode(&e)
			gotEvents = append(gotEvents, e)
			w.WriteHeader(http.StatusOK)
		}))
		defer hookSrv.Close()

		org := testOrg(t, queries, pool)
		mon := testUptimeMonitor(t, queries, org.ID, target.URL)
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": hookSrv.URL, "secret": "shh"})
		attachNotificationChannel(t, queries, channel.ID, "uptime", mon.ID)

		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		checkUptimeMonitors(context.Background(), n) // 2nd failure trips down + webhook
		WaitForAlerts()

		up.Store(true)
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		checkUptimeMonitors(context.Background(), n) // recovery + webhook
		WaitForAlerts()

		if len(gotEvents) != 2 {
			t.Fatalf("want 2 webhook events (down, recovery), got %d: %+v", len(gotEvents), gotEvents)
		}
		if gotEvents[0].EventType != "down" || gotEvents[0].Reason == "" {
			t.Fatalf("want a down event with a reason, got %+v", gotEvents[0])
		}
		if gotEvents[1].EventType != "recovery" || gotEvents[1].DowntimeDuration == "" {
			t.Fatalf("want a recovery event with a non-empty downtime duration, got %+v", gotEvents[1])
		}
	})

	t.Run("a slow webhook holds up neither the check loop nor the incident's alert count", func(t *testing.T) {
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer target.Close()

		release := make(chan struct{})
		releaseHook := sync.OnceFunc(func() { close(release) })
		hookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-release
			w.WriteHeader(http.StatusOK)
		}))
		defer hookSrv.Close()
		defer releaseHook()

		org := testOrg(t, queries, pool)
		mon := testUptimeMonitor(t, queries, org.ID, target.URL)
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": hookSrv.URL, "secret": "shh"})
		attachNotificationChannel(t, queries, channel.ID, "uptime", mon.ID)

		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		done := make(chan struct{})
		go func() {
			checkUptimeMonitors(context.Background(), n) // 2nd failure trips down; its webhook hangs
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("the check loop waited for the webhook to answer")
		}

		releaseHook()
		WaitForAlerts()
		var alertCount int32
		if err := pool.QueryRow(context.Background(),
			"SELECT alert_count FROM uptime_incidents WHERE monitor_id = $1", mon.ID,
		).Scan(&alertCount); err != nil {
			t.Fatalf("read incident: %v", err)
		}
		if alertCount != 1 {
			t.Fatalf("want the delivered alert counted once, got alert_count=%d", alertCount)
		}
	})

	t.Run("records a check row for every poll", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		mon := testUptimeMonitor(t, queries, org.ID, srv.URL)
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()

		var count int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM uptime_checks WHERE monitor_id = $1", mon.ID).Scan(&count); err != nil {
			t.Fatalf("count checks: %v", err)
		}
		if count != 1 {
			t.Fatalf("want 1 check recorded, got %d", count)
		}
	})

	t.Run("a monitor under an active maintenance window is excluded", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		org := testOrg(t, queries, pool)
		mon := testUptimeMonitor(t, queries, org.ID, srv.URL)
		var windowID uuid.UUID
		if err := pool.QueryRow(context.Background(),
			"INSERT INTO maintenance_windows (org_id, title, message, starts_at) VALUES ($1, 'Scheduled', '', NOW() - INTERVAL '1 minute') RETURNING id",
			org.ID,
		).Scan(&windowID); err != nil {
			t.Fatalf("seed maintenance window: %v", err)
		}
		mustExecWorker(t, pool, "INSERT INTO maintenance_window_monitors (window_id, monitor_type, monitor_id) VALUES ($1, 'uptime', $2)", windowID, mon.ID)

		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()

		var count int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM uptime_checks WHERE monitor_id = $1", mon.ID).Scan(&count); err != nil {
			t.Fatalf("count checks: %v", err)
		}
		if count != 0 {
			t.Fatalf("want no check performed under maintenance, got %d", count)
		}
	})
}

// ─── SSL alert building (pure functions) ──────────────────────────────────

func TestCrossedExpiryThreshold(t *testing.T) {
	cases := []struct {
		name       string
		daysLeft   int
		thresholds []int32
		alerted    [3]bool
		want       bool
		wantFlags  [3]bool
	}{
		{"before the first threshold: none", 20, []int32{14, 7, 3}, [3]bool{}, false, [3]bool{}},
		{"at the first threshold: warns once for it", 14, []int32{14, 7, 3}, [3]bool{}, true, [3]bool{true, false, false}},
		{"at the second: warns for it", 7, []int32{14, 7, 3}, [3]bool{true, false, false}, true, [3]bool{true, true, false}},
		{"at the third: warns for it", 3, []int32{14, 7, 3}, [3]bool{true, true, false}, true, [3]bool{true, true, true}},
		{"first checked at 10 days with 30, 14 and 7: warns for 14 and counts 30 as warned", 10, []int32{30, 14, 7}, [3]bool{}, true, [3]bool{true, true, false}},
		{"the day after: no stale 30-day warning", 9, []int32{30, 14, 7}, [3]bool{true, true, false}, false, [3]bool{true, true, false}},
		{"expired: warns for the last threshold", -1, []int32{30, 14, 7}, [3]bool{true, true, false}, true, [3]bool{true, true, true}},
		{"every threshold already warned: none", 3, []int32{30, 14, 7}, [3]bool{true, true, true}, false, [3]bool{true, true, true}},
		{"beyond the first threshold: none", 45, []int32{30, 14, 7}, [3]bool{}, false, [3]bool{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.alerted
			if got := crossedExpiryThreshold(tc.daysLeft, tc.thresholds, &f[0], &f[1], &f[2]); got != tc.want {
				t.Fatalf("crossed = %v, want %v", got, tc.want)
			}
			if f != tc.wantFlags {
				t.Fatalf("flags = %v, want %v", f, tc.wantFlags)
			}
		})
	}
}

func TestSslExpiredMessages(t *testing.T) {
	m := db.SslMonitor{Name: "Prod API", Hostname: "api.example.com"}
	subject, telegramMsg, emailHTML := sslExpiredMessages(m, "2026-01-01")

	if !strings.Contains(subject, "Prod API") || !strings.Contains(subject, "expired") {
		t.Fatalf("want subject to name the monitor and say expired, got %q", subject)
	}
	if !strings.Contains(telegramMsg, "api.example.com") || !strings.Contains(telegramMsg, "2026-01-01") {
		t.Fatalf("want telegram message to include hostname and date, got %q", telegramMsg)
	}
	if !strings.Contains(emailHTML, "api.example.com") {
		t.Fatalf("want email HTML to include hostname, got %q", emailHTML)
	}
}

func TestSslExpiringSoonMessages(t *testing.T) {
	m := db.SslMonitor{Name: "Prod API", Hostname: "api.example.com"}
	subject, telegramMsg, emailHTML := sslExpiringSoonMessages(m, 7, "2026-01-08")

	if !strings.Contains(subject, "Prod API") || !strings.Contains(subject, "7 days") {
		t.Fatalf("want subject to name the monitor and say 7 days, got %q", subject)
	}
	if !strings.Contains(telegramMsg, "api.example.com") || !strings.Contains(telegramMsg, "7 days") {
		t.Fatalf("want telegram message to include hostname and day count, got %q", telegramMsg)
	}
	if !strings.Contains(emailHTML, "2026-01-08") {
		t.Fatalf("want email HTML to include the expiry date, got %q", emailHTML)
	}
}

func TestSslThresholdAlert(t *testing.T) {
	m := db.SslMonitor{Name: "Prod API", Hostname: "api.example.com", ExpiryThresholds: []int32{30, 14, 7}}
	expiresAt := time.Now().Add(5 * 24 * time.Hour)

	t.Run("returns nil when no new threshold is crossed", func(t *testing.T) {
		alerted30d, alerted14d, alerted7d := true, true, true // already alerted at every threshold
		alert := sslThresholdAlert(m, 5, expiresAt, &alerted30d, &alerted14d, &alerted7d)
		if alert != nil {
			t.Fatalf("want nil, got %+v", alert)
		}
	})

	t.Run("builds an expired-phrased alert for negative days left", func(t *testing.T) {
		alerted30d, alerted14d, alerted7d := false, false, false
		alert := sslThresholdAlert(m, -2, expiresAt, &alerted30d, &alerted14d, &alerted7d)
		if alert == nil {
			t.Fatal("want a non-nil alert")
		}
		if !strings.Contains(alert.EmailSubject, "expired") {
			t.Fatalf("want an 'expired' subject, got %q", alert.EmailSubject)
		}
		if alert.Webhook == nil || alert.Webhook.EventType != "down" || alert.Webhook.MonitorType != "ssl" {
			t.Fatalf("want a down/ssl webhook event, got %+v", alert.Webhook)
		}
		if alert.Slack == nil {
			t.Fatal("want a non-nil Slack message")
		}
	})

	t.Run("builds an expiring-soon-phrased alert for non-negative days left", func(t *testing.T) {
		alerted30d, alerted14d, alerted7d := false, false, false
		alert := sslThresholdAlert(m, 5, expiresAt, &alerted30d, &alerted14d, &alerted7d)
		if alert == nil {
			t.Fatal("want a non-nil alert")
		}
		if !strings.Contains(alert.EmailSubject, "expires in 5 days") {
			t.Fatalf("want an 'expires in 5 days' subject, got %q", alert.EmailSubject)
		}
	})
}

func TestBuildSSLCheckResult(t *testing.T) {
	baseMonitor := db.SslMonitor{
		Name: "Prod API", Hostname: "api.example.com",
		AlertsEnabled: true, MaxAlertsPerIncident: 3, ExpiryThresholds: []int32{30, 14, 7},
	}

	t.Run("PRD expiry-thresholds: with 14, 7 and 3, up at 20 days left and expiring soon at 14", func(t *testing.T) {
		m := baseMonitor
		m.ExpiryThresholds = []int32{14, 7, 3}
		if r := buildSSLCheckResult(m, time.Now().Add(20*24*time.Hour), "Let's Encrypt", 20, nil); r.status != db.SslMonitorStatusUp || r.alert != nil {
			t.Fatalf("20 days left: want up and no warning, got %q, alert %v", r.status, r.alert != nil)
		}
		if r := buildSSLCheckResult(m, time.Now().Add(14*24*time.Hour), "Let's Encrypt", 14, nil); r.status != db.SslMonitorStatusExpiringSoon || r.alert == nil {
			t.Fatalf("14 days left: want expiring soon and a warning, got %q, alert %v", r.status, r.alert != nil)
		}
	})

	t.Run("a check error sets status error and increments consecutive failures", func(t *testing.T) {
		m := baseMonitor
		m.Status = db.SslMonitorStatusError
		m.ConsecutiveFailures = 2
		m.AlertCount = 3 // at the cap
		r := buildSSLCheckResult(m, time.Time{}, "", 0, fmt.Errorf("dial tcp: connection refused"))

		if r.status != db.SslMonitorStatusError {
			t.Fatalf("want status error, got %q", r.status)
		}
		if !r.errorMsgParam.Valid || r.errorMsgParam.String == "" {
			t.Fatal("want a non-empty error message")
		}
		if r.consecutiveFailures != 3 {
			t.Fatalf("want consecutiveFailures 3, got %d", r.consecutiveFailures)
		}
		if r.alert != nil {
			t.Fatal("want no alert once the error has reached the per-incident cap")
		}
	})

	t.Run("an error after an expiring certificate starts a new incident and alerts", func(t *testing.T) {
		m := baseMonitor
		m.Status = db.SslMonitorStatusExpiringSoon
		m.ConsecutiveFailures, m.AlertCount = 30, 3 // the 30/14/7-day alerts used the cap
		r := buildSSLCheckResult(m, time.Time{}, "", 0, fmt.Errorf("tls: failed to verify certificate: x509: certificate has expired or is not yet valid"))

		if r.alert == nil {
			t.Fatal("want an alert when the certificate fails to verify")
		}
		if r.alert.Webhook.EventType != "down" || !strings.Contains(r.alert.Webhook.Reason, "certificate has expired") {
			t.Fatalf("want a down event carrying the error, got %q %q", r.alert.Webhook.EventType, r.alert.Webhook.Reason)
		}
		if r.consecutiveFailures != 1 || r.alertCount != 1 {
			t.Fatalf("want consecutiveFailures 1 and alertCount 1, got %d and %d", r.consecutiveFailures, r.alertCount)
		}
	})

	t.Run("an error message is escaped in the email and Telegram text", func(t *testing.T) {
		r := buildSSLCheckResult(baseMonitor, time.Time{}, "", 0, fmt.Errorf("x509: certificate is valid for <b>evil</b>"))

		if r.alert == nil || strings.Contains(r.alert.EmailHTML, "<b>evil</b>") || strings.Contains(r.alert.Telegram, "<b>evil</b>") {
			t.Fatal("want the error message HTML-escaped in the alert")
		}
	})

	t.Run("PRD expiry-thresholds: a warning goes out past the alert limit and the alert filter", func(t *testing.T) {
		m := baseMonitor
		m.ExpiryThresholds = []int32{14, 7, 3}
		m.Status = db.SslMonitorStatusExpiringSoon
		m.Alerted30d = true // the 14-day warning went out
		m.MaxAlertsPerIncident, m.AlertCount = 1, 1
		m.AlertAfterNFailures = 3
		r := buildSSLCheckResult(m, time.Now().Add(7*24*time.Hour), "Let's Encrypt", 7, nil)
		if r.alert == nil || !r.alerted14d {
			t.Fatal("want the 7-day warning past a limit of 1 and a filter of 3")
		}
	})

	t.Run("a check error alerts at each daily check up to three times, whatever the monitor's old alert filter and limit, and respects muting", func(t *testing.T) {
		checkErr := fmt.Errorf("dial tcp: connection refused")
		m := baseMonitor
		m.AlertAfterNFailures = 1
		if r := buildSSLCheckResult(m, time.Time{}, "", 0, checkErr); r.alert == nil {
			t.Fatal("want an alert on the first failed day despite an alert filter of 1")
		}
		m = baseMonitor
		m.Status = db.SslMonitorStatusError
		m.MaxAlertsPerIncident = 1
		m.ConsecutiveFailures, m.AlertCount = 1, 1
		if r := buildSSLCheckResult(m, time.Time{}, "", 0, checkErr); r.alert == nil {
			t.Fatal("want a second alert despite an alert limit of 1")
		}
		m.MaxAlertsPerIncident = 0 // used to mean no limit
		m.ConsecutiveFailures, m.AlertCount = 3, 3
		if r := buildSSLCheckResult(m, time.Time{}, "", 0, checkErr); r.alert != nil {
			t.Fatal("want no fourth alert in one incident")
		}
		m = baseMonitor
		m.AlertsEnabled = false
		if r := buildSSLCheckResult(m, time.Time{}, "", 0, checkErr); r.alert != nil {
			t.Fatal("want no alert when alerts are disabled")
		}
	})

	t.Run("a working check after an alerted error sends a recovery and resets the incident", func(t *testing.T) {
		m := baseMonitor
		m.Status = db.SslMonitorStatusError
		m.ConsecutiveFailures, m.AlertCount = 2, 2
		r := buildSSLCheckResult(m, time.Now().Add(20*24*time.Hour), "Let's Encrypt", 20, nil)

		if r.recovery == nil || r.recovery.Webhook.EventType != "recovery" || r.recovery.Webhook.DowntimeDuration != "about 2 days" {
			t.Fatalf("want a recovery with about 2 days of downtime, got %+v", r.recovery)
		}
		if r.alert == nil || r.consecutiveFailures != 1 || r.alertCount != 1 {
			t.Fatalf("want the 30-day alert counted from a fresh incident, got alert=%v failures=%d count=%d", r.alert != nil, r.consecutiveFailures, r.alertCount)
		}
	})

	t.Run("a working check after an error nobody was alerted about sends no recovery", func(t *testing.T) {
		m := baseMonitor
		m.Status = db.SslMonitorStatusError
		m.ConsecutiveFailures = 1
		r := buildSSLCheckResult(m, time.Now().Add(60*24*time.Hour), "Let's Encrypt", 60, nil)

		if r.recovery != nil {
			t.Fatal("want no recovery for an error that never alerted")
		}
	})

	t.Run("more than 30 days left is up and resets alert state", func(t *testing.T) {
		m := baseMonitor
		m.Alerted30d, m.Alerted14d, m.Alerted7d = true, true, true
		m.ConsecutiveFailures = 4
		m.AlertCount = 2
		expiresAt := time.Now().Add(60 * 24 * time.Hour)

		r := buildSSLCheckResult(m, expiresAt, "Let's Encrypt", 60, nil)

		if r.status != db.SslMonitorStatusUp {
			t.Fatalf("want status up, got %q", r.status)
		}
		if r.alerted30d || r.alerted14d || r.alerted7d {
			t.Fatal("want all alerted flags reset on renewal")
		}
		if r.consecutiveFailures != 0 || r.alertCount != 0 {
			t.Fatalf("want consecutiveFailures and alertCount reset to 0, got %d and %d", r.consecutiveFailures, r.alertCount)
		}
		if r.alert != nil {
			t.Fatal("want no alert when the cert is comfortably valid")
		}
	})

	t.Run("expiring soon with alerts enabled crosses the threshold and alerts", func(t *testing.T) {
		m := baseMonitor
		expiresAt := time.Now().Add(5 * 24 * time.Hour)

		r := buildSSLCheckResult(m, expiresAt, "Let's Encrypt", 5, nil)

		if r.status != db.SslMonitorStatusExpiringSoon {
			t.Fatalf("want status expiring_soon, got %q", r.status)
		}
		if r.alert == nil {
			t.Fatal("want an alert on first crossing of the 7-day threshold")
		}
		if r.alertCount != 1 {
			t.Fatalf("want alertCount 1, got %d", r.alertCount)
		}
	})

	t.Run("expired sets status expired", func(t *testing.T) {
		m := baseMonitor
		expiresAt := time.Now().Add(-24 * time.Hour)

		r := buildSSLCheckResult(m, expiresAt, "Let's Encrypt", -1, nil)

		if r.status != db.SslMonitorStatusExpired {
			t.Fatalf("want status expired, got %q", r.status)
		}
	})

	t.Run("alerts disabled crosses the threshold but sends no alert", func(t *testing.T) {
		m := baseMonitor
		m.AlertsEnabled = false
		expiresAt := time.Now().Add(5 * 24 * time.Hour)

		r := buildSSLCheckResult(m, expiresAt, "Let's Encrypt", 5, nil)

		if r.alert != nil {
			t.Fatal("want no alert when alerts are disabled")
		}
	})
}

// ─── checkSSLMonitors / checkOneSSLMonitor ────────────────────────────────

func TestCheckSSLMonitors(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	tg := telegram.NewClient("")
	mailer := email.NewSender("")
	wh := webhook.NewClient()
	logger := testLogger()
	n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, Logger: logger}

	t.Run("a connection failure is recorded as an error status", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testSSLMonitor(t, queries, org.ID, "this-host-does-not-exist.invalid")

		checkSSLMonitors(context.Background(), n) // first error: rechecked before it shows
		WaitForAlerts()
		forceDueNow(t, pool, "ssl_monitors", mon.ID)
		checkSSLMonitors(context.Background(), n)
		WaitForAlerts()

		var status, errorMsg string
		var lastCheckedAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(),
			"SELECT status, error_msg, last_checked_at FROM ssl_monitors WHERE id = $1", mon.ID,
		).Scan(&status, &errorMsg, &lastCheckedAt); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "error" {
			t.Fatalf("want status error, got %q", status)
		}
		if errorMsg == "" {
			t.Fatal("want a non-empty error message")
		}
		if !lastCheckedAt.Valid {
			t.Fatal("want last_checked_at set")
		}
	})

	t.Run("a monitor under an active maintenance window is excluded", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testSSLMonitor(t, queries, org.ID, "this-host-does-not-exist.invalid")
		var windowID uuid.UUID
		if err := pool.QueryRow(context.Background(),
			"INSERT INTO maintenance_windows (org_id, title, message, starts_at) VALUES ($1, 'Scheduled', '', NOW() - INTERVAL '1 minute') RETURNING id",
			org.ID,
		).Scan(&windowID); err != nil {
			t.Fatalf("seed maintenance window: %v", err)
		}
		mustExecWorker(t, pool, "INSERT INTO maintenance_window_monitors (window_id, monitor_type, monitor_id) VALUES ($1, 'ssl', $2)", windowID, mon.ID)

		checkSSLMonitors(context.Background(), n)
		WaitForAlerts()

		var status string
		if err := pool.QueryRow(context.Background(), "SELECT status FROM ssl_monitors WHERE id = $1", mon.ID).Scan(&status); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "waiting" {
			t.Fatalf("want status unchanged (waiting) under maintenance, got %q", status)
		}
	})
	t.Run("a first error is rechecked about 30 seconds later before the monitor shows Error", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testSSLMonitor(t, queries, org.ID, "this-host-does-not-exist.invalid")

		checkSSLMonitors(context.Background(), n)
		WaitForAlerts()
		var status string
		var pending bool
		var recheckIn float64
		if err := pool.QueryRow(context.Background(),
			"SELECT status, recheck_pending, EXTRACT(EPOCH FROM next_check_at - last_checked_at) FROM ssl_monitors WHERE id = $1", mon.ID,
		).Scan(&status, &pending, &recheckIn); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "waiting" || !pending || recheckIn < 29 || recheckIn > 31 {
			t.Fatalf("want status unchanged with a recheck due in 30 s, got status=%q pending=%v in=%.0f s", status, pending, recheckIn)
		}

		forceDueNow(t, pool, "ssl_monitors", mon.ID)
		checkSSLMonitors(context.Background(), n)
		WaitForAlerts()
		if err := pool.QueryRow(context.Background(),
			"SELECT status, recheck_pending FROM ssl_monitors WHERE id = $1", mon.ID,
		).Scan(&status, &pending); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "error" || pending {
			t.Fatalf("want error with no recheck pending once the recheck fails too, got status=%q pending=%v", status, pending)
		}
	})

	t.Run("a checked certificate is not checked again until a day later", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testSSLMonitor(t, queries, org.ID, "this-host-does-not-exist.invalid")

		checkSSLMonitors(context.Background(), n) // first error: rechecked before it shows
		WaitForAlerts()
		forceDueNow(t, pool, "ssl_monitors", mon.ID)
		checkSSLMonitors(context.Background(), n)
		WaitForAlerts()
		var firstCheck, nextCheck pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(),
			"SELECT last_checked_at, next_check_at FROM ssl_monitors WHERE id = $1", mon.ID,
		).Scan(&firstCheck, &nextCheck); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if !firstCheck.Valid {
			t.Fatal("want the monitor checked")
		}
		if got, want := nextCheck.Time.UTC().Truncate(24*time.Hour), firstCheck.Time.UTC().Truncate(24*time.Hour).Add(24*time.Hour); !got.Equal(want) {
			t.Fatalf("want the next check on the next UTC day, %v, got %v", want, nextCheck.Time.UTC())
		}

		checkSSLMonitors(context.Background(), n)
		WaitForAlerts()
		var secondCheck pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(), "SELECT last_checked_at FROM ssl_monitors WHERE id = $1", mon.ID).Scan(&secondCheck); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if !secondCheck.Time.Equal(firstCheck.Time) {
			t.Fatal("want no second check within the day")
		}
	})
}

// ─── checkDomainMonitors / checkOneDomainMonitor ──────────────────────────
//
// Unlike CheckTLS, the RDAP lookup goes through an injectable
// *rdap.Client (rdap.NewClientWithHTTPClient), so both the success and
// error paths are testable against a local httptest server — no live
// network dependency.

func TestCheckDomainMonitors(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	tg := telegram.NewClient("")
	mailer := email.NewSender("")
	wh := webhook.NewClient()
	logger := testLogger()

	t.Run("a lookup failure is recorded as an error status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "this-domain-does-not-exist.invalid")

		checkDomainMonitors(context.Background(), n) // first error: rechecked before it shows
		WaitForAlerts()
		forceDueNow(t, pool, "domain_monitors", mon.ID)
		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()

		var status, errorMsg string
		var lastCheckedAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(),
			"SELECT status, error_msg, last_checked_at FROM domain_monitors WHERE id = $1", mon.ID,
		).Scan(&status, &errorMsg, &lastCheckedAt); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "error" {
			t.Fatalf("want status error, got %q", status)
		}
		if errorMsg == "" {
			t.Fatal("want a non-empty error message")
		}
		if !lastCheckedAt.Valid {
			t.Fatal("want last_checked_at set")
		}
	})

	t.Run("an error that passes its recheck never shows as Error", func(t *testing.T) {
		var fail atomic.Bool
		fail.Store(true)
		expiresAt := time.Now().Add(90 * 24 * time.Hour).UTC().Truncate(time.Second)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if fail.Load() {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_, _ = fmt.Fprintf(w, `{"events": [{"eventAction": "expiration", "eventDate": %q}]}`, expiresAt.Format(time.RFC3339))
		}))
		defer srv.Close()
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "example.com")

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()
		var status string
		if err := pool.QueryRow(context.Background(), "SELECT status FROM domain_monitors WHERE id = $1", mon.ID).Scan(&status); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status == "error" {
			t.Fatal("want no Error before the recheck")
		}

		fail.Store(false)
		forceDueNow(t, pool, "domain_monitors", mon.ID)
		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()
		var pending bool
		if err := pool.QueryRow(context.Background(), "SELECT status, recheck_pending FROM domain_monitors WHERE id = $1", mon.ID).Scan(&status, &pending); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "up" || pending {
			t.Fatalf("want up with no recheck pending after a passing recheck, got status=%q pending=%v", status, pending)
		}
	})

	t.Run("a successful lookup records registrar and expiry", func(t *testing.T) {
		expiresAt := time.Now().Add(90 * 24 * time.Hour).UTC().Truncate(time.Second)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprintf(w, `{
				"events": [{"eventAction": "expiration", "eventDate": %q}],
				"entities": [{"roles": ["registrar"], "handle": "REG-1", "vcardArray": ["vcard", [["fn", {}, "text", "Test Registrar"]]]}]
			}`, expiresAt.Format(time.RFC3339))
		}))
		defer srv.Close()
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "example.com")

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()

		var status, registrar string
		var gotExpiresAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(),
			"SELECT status, registrar, expires_at FROM domain_monitors WHERE id = $1", mon.ID,
		).Scan(&status, &registrar, &gotExpiresAt); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "up" {
			t.Fatalf("want status up, got %q", status)
		}
		if registrar != "Test Registrar" {
			t.Fatalf("want registrar Test Registrar, got %q", registrar)
		}
		if !gotExpiresAt.Valid || !gotExpiresAt.Time.Equal(expiresAt) {
			t.Fatalf("want expiresAt %v, got %v", expiresAt, gotExpiresAt.Time)
		}
	})

	// whoisNotifiers answers every WHOIS query with answer. RDAP answers 404
	// for anything else due in the shared test database, which other
	// packages' tests may be filling at the same time.
	whoisNotifiers := func(t *testing.T, answer string) Notifiers {
		t.Helper()
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ln.Close() })
		go func() {
			for {
				conn, err := ln.Accept()
				if err != nil {
					return
				}
				_, _ = bufio.NewReader(conn).ReadString('\n')
				_, _ = conn.Write([]byte(answer))
				_ = conn.Close()
			}
		}()
		rdapSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		t.Cleanup(rdapSrv.Close)
		return Notifiers{
			Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, Logger: logger,
			RDAP:  rdap.NewClientWithHTTPClient(rdapSrv.Client(), rdapSrv.URL+"/domain/"),
			WHOIS: whois.NewClientWithAddr(func(string) string { return ln.Addr().String() }),
		}
	}

	domainRow := func(t *testing.T, id uuid.UUID) (status, registrar, errorMsg string, expiresAt pgtype.Timestamptz) {
		t.Helper()
		var reg, msg pgtype.Text
		if err := pool.QueryRow(context.Background(),
			"SELECT status, registrar, error_msg, expires_at FROM domain_monitors WHERE id = $1", id,
		).Scan(&status, &reg, &msg, &expiresAt); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		return status, reg.String, msg.String, expiresAt
	}

	t.Run("a TLD without RDAP is looked up over WHOIS (ADR domain-lookups)", func(t *testing.T) {
		expires := time.Now().AddDate(0, 0, 200).UTC()
		n := whoisNotifiers(t, fmt.Sprintf("domain:       sagsuget.co.il\nvalidity:     %s\nregistrar name: Live\n", expires.Format("02-01-2006")))
		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "sagsuget.co.il")

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()

		status, registrar, _, expiresAt := domainRow(t, mon.ID)
		if status != "up" || registrar != "Live" {
			t.Fatalf("want up with registrar Live, got %q / %q", status, registrar)
		}
		if !expiresAt.Valid || expiresAt.Time.Format("2006-01-02") != expires.Format("2006-01-02") {
			t.Fatalf("want expiry %s, got %v", expires.Format("2006-01-02"), expiresAt.Time)
		}
	})

	t.Run("a domain the WHOIS registry doesn't know is an error, not expired", func(t *testing.T) {
		n := whoisNotifiers(t, "% No data was found to match the request criteria.\n")
		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "nobody-registered-this.co.il")

		checkDomainMonitors(context.Background(), n) // first error: rechecked before it shows
		WaitForAlerts()
		forceDueNow(t, pool, "domain_monitors", mon.ID)
		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()

		status, _, errorMsg, _ := domainRow(t, mon.ID)
		if status != "error" || !strings.Contains(errorMsg, "not found in registry (whois)") {
			t.Fatalf("want an error saying the domain isn't in the registry, got %q / %q", status, errorMsg)
		}
	})

	t.Run("a TLD whose registry publishes no expiry says so instead of asking anyone", func(t *testing.T) {
		n := whoisNotifiers(t, "")
		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "example.de")

		checkDomainMonitors(context.Background(), n) // first error: rechecked before it shows
		WaitForAlerts()
		forceDueNow(t, pool, "domain_monitors", mon.ID)
		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()

		status, _, errorMsg, _ := domainRow(t, mon.ID)
		if status != "error" || !strings.Contains(errorMsg, ".de registry doesn't publish domain expiry dates") {
			t.Fatalf("want the .de explanation, got %q / %q", status, errorMsg)
		}
	})

	t.Run("a monitor under an active maintenance window is excluded", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "this-domain-does-not-exist.invalid")
		var windowID uuid.UUID
		if err := pool.QueryRow(context.Background(),
			"INSERT INTO maintenance_windows (org_id, title, message, starts_at) VALUES ($1, 'Scheduled', '', NOW() - INTERVAL '1 minute') RETURNING id",
			org.ID,
		).Scan(&windowID); err != nil {
			t.Fatalf("seed maintenance window: %v", err)
		}
		mustExecWorker(t, pool, "INSERT INTO maintenance_window_monitors (window_id, monitor_type, monitor_id) VALUES ($1, 'domain', $2)", windowID, mon.ID)

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()

		var status string
		if err := pool.QueryRow(context.Background(), "SELECT status FROM domain_monitors WHERE id = $1", mon.ID).Scan(&status); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "waiting" {
			t.Fatalf("want status unchanged (waiting) under maintenance, got %q", status)
		}
	})

	t.Run("crossing the 30-day threshold sends one alert via the fallback email", func(t *testing.T) {
		expiresAt := time.Now().Add(20 * 24 * time.Hour).UTC().Truncate(time.Second)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprintf(w, `{"events": [{"eventAction": "expiration", "eventDate": %q}]}`, expiresAt.Format(time.RFC3339))
		}))
		defer srv.Close()
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		testUser(t, queries, org.ID) // fallback email recipient (ADR alerting)
		mon := testDomainMonitor(t, queries, org.ID, "example.com")

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()

		var status string
		var alerted30d, alerted14d, alerted7d bool
		if err := pool.QueryRow(context.Background(),
			"SELECT status, alerted_30d, alerted_14d, alerted_7d FROM domain_monitors WHERE id = $1", mon.ID,
		).Scan(&status, &alerted30d, &alerted14d, &alerted7d); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "expiring_soon" {
			t.Fatalf("want status expiring_soon, got %q", status)
		}
		if !alerted30d || alerted14d || alerted7d {
			t.Fatalf("want only alerted_30d set, got 30d=%v 14d=%v 7d=%v", alerted30d, alerted14d, alerted7d)
		}
	})
	t.Run("PRD expiry-thresholds: with 7, 3 and 1, 20 days left is up and sends nothing", func(t *testing.T) {
		expiresAt := time.Now().Add(20 * 24 * time.Hour).UTC().Truncate(time.Second)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprintf(w, `{"events": [{"eventAction": "expiration", "eventDate": %q}]}`, expiresAt.Format(time.RFC3339))
		}))
		defer srv.Close()
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "example.com")
		mustExecWorker(t, pool, "UPDATE domain_monitors SET expiry_thresholds = '{7,3,1}' WHERE id = $1", mon.ID)

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()

		var status string
		var alerted30d bool
		if err := pool.QueryRow(context.Background(),
			"SELECT status, alerted_30d FROM domain_monitors WHERE id = $1", mon.ID,
		).Scan(&status, &alerted30d); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "up" || alerted30d {
			t.Fatalf("want up with no warning, got %q, first warned %v", status, alerted30d)
		}
	})
	t.Run("PRD expiry-thresholds: a warning goes out past the alert limit and the alert filter", func(t *testing.T) {
		expiresAt := time.Now().Add(10 * 24 * time.Hour).UTC().Truncate(time.Second)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprintf(w, `{"events": [{"eventAction": "expiration", "eventDate": %q}]}`, expiresAt.Format(time.RFC3339))
		}))
		defer srv.Close()
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "example.com")
		mustExecWorker(t, pool, `UPDATE domain_monitors SET status = 'expiring_soon', alerted_30d = true,
			max_alerts_per_incident = 1, alert_count = 1, alert_after_n_failures = 3 WHERE id = $1`, mon.ID)

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()

		var alerted14d bool
		if err := pool.QueryRow(context.Background(), "SELECT alerted_14d FROM domain_monitors WHERE id = $1", mon.ID).Scan(&alerted14d); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if !alerted14d {
			t.Fatal("want the 14-day warning past a limit of 1 and a filter of 3")
		}
	})
	t.Run("expiring sends its alert after all three warnings, past the cap, and only once", func(t *testing.T) {
		expiresAt := time.Now().Add(-24 * time.Hour).UTC().Truncate(time.Second)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprintf(w, `{"events": [{"eventAction": "expiration", "eventDate": %q}]}`, expiresAt.Format(time.RFC3339))
		}))
		defer srv.Close()
		// The webhook recorder is a local server, which webhook.NewClient refuses to dial.
		localWH := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: localWH, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "example.com")
		sent := webhookRecorder(t, queries, org.ID, "domain", mon.ID)
		// The 30, 14 and 7-day warnings went out and used up the default cap of 3.
		mustExecWorker(t, pool, `UPDATE domain_monitors SET status = 'expiring_soon', alerted_30d = true, alerted_14d = true,
			alerted_7d = true, alert_count = 3, max_alerts_per_incident = 3 WHERE id = $1`, mon.ID)

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()
		if got := sent(); got != 1 {
			t.Fatalf("want the expired alert sent, got %d alerts", got)
		}

		forceDueNow(t, pool, "domain_monitors", mon.ID)
		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()
		if got := sent(); got != 1 {
			t.Fatalf("want no second expired alert the next day, got %d alerts", got)
		}
	})
	t.Run("a failed lookup keeps the last known expiry and still warns on it", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()
		localWH := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: localWH, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "example.com")
		sent := webhookRecorder(t, queries, org.ID, "domain", mon.ID)
		// Already in error, so this failure isn't held for a recheck; the 30
		// and 14-day warnings went out before the registry stopped answering.
		mustExecWorker(t, pool, `UPDATE domain_monitors SET status = 'error', expires_at = NOW() + INTERVAL '5 days',
			alerted_30d = true, alerted_14d = true, alert_count = 2 WHERE id = $1`, mon.ID)

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()
		if got := sent(); got != 1 {
			t.Fatalf("want the 7-day warning sent from the known expiry, got %d alerts", got)
		}
		var status string
		var expiresAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(),
			"SELECT status, expires_at FROM domain_monitors WHERE id = $1", mon.ID,
		).Scan(&status, &expiresAt); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if status != "error" || !expiresAt.Valid {
			t.Fatalf("want status error with the known expiry kept, got status=%q expires_at valid=%v", status, expiresAt.Valid)
		}
	})
	t.Run("a failed lookup alerts once when the known expiry passes", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()
		localWH := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: localWH, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, "example.com")
		sent := webhookRecorder(t, queries, org.ID, "domain", mon.ID)
		// Checked a day ago with less than a day left; a day past expiry now.
		mustExecWorker(t, pool, `UPDATE domain_monitors SET status = 'error', expires_at = NOW() - INTERVAL '25 hours',
			last_checked_at = NOW() - INTERVAL '26 hours', alerted_30d = true, alerted_14d = true, alerted_7d = true,
			alert_count = 3 WHERE id = $1`, mon.ID)

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()
		if got := sent(); got != 1 {
			t.Fatalf("want the expired alert sent from the known expiry, got %d alerts", got)
		}

		forceDueNow(t, pool, "domain_monitors", mon.ID)
		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()
		if got := sent(); got != 1 {
			t.Fatalf("want no second expired alert the next day, got %d alerts", got)
		}
	})
	t.Run("a checked domain is not looked up again until a day later", func(t *testing.T) {
		domain := "once-a-day-" + uuid.NewString()[:8] + ".com"
		var lookups atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/"+domain) {
				lookups.Add(1)
			}
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()
		n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, RDAP: rdap.NewClientWithHTTPClient(srv.Client(), srv.URL+"/domain/"), Logger: logger}

		org := testOrg(t, queries, pool)
		mon := testDomainMonitor(t, queries, org.ID, domain)

		checkDomainMonitors(context.Background(), n) // first error: rechecked before it shows
		WaitForAlerts()
		forceDueNow(t, pool, "domain_monitors", mon.ID)
		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()
		var lastCheck, nextCheck pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(),
			"SELECT last_checked_at, next_check_at FROM domain_monitors WHERE id = $1", mon.ID,
		).Scan(&lastCheck, &nextCheck); err != nil {
			t.Fatalf("query monitor: %v", err)
		}
		if !lastCheck.Valid {
			t.Fatal("want the domain checked")
		}
		if got, want := nextCheck.Time.UTC().Truncate(24*time.Hour), lastCheck.Time.UTC().Truncate(24*time.Hour).Add(24*time.Hour); !got.Equal(want) {
			t.Fatalf("want the next check on the next UTC day, %v, got %v", want, nextCheck.Time.UTC())
		}

		checkDomainMonitors(context.Background(), n)
		WaitForAlerts()
		if got := lookups.Load(); got != 2 {
			t.Fatalf("want the lookup and its recheck, then none within the day, got %d", got)
		}
	})
}

func TestDomainExpiredMessages(t *testing.T) {
	m := db.DomainMonitor{Name: "Prod domain", Domain: "example.com"}
	subject, telegramMsg, emailHTML := domainExpiredMessages(m, "2026-01-01")

	if !strings.Contains(subject, "Prod domain") || !strings.Contains(subject, "expired") {
		t.Fatalf("want subject to name the monitor and say expired, got %q", subject)
	}
	if !strings.Contains(telegramMsg, "example.com") || !strings.Contains(telegramMsg, "2026-01-01") {
		t.Fatalf("want telegram message to include the domain and date, got %q", telegramMsg)
	}
	if !strings.Contains(emailHTML, "example.com") {
		t.Fatalf("want email HTML to include the domain, got %q", emailHTML)
	}
}

func TestDomainExpiringSoonMessages(t *testing.T) {
	m := db.DomainMonitor{Name: "Prod domain", Domain: "example.com"}
	subject, telegramMsg, emailHTML := domainExpiringSoonMessages(m, 7, "2026-01-08")

	if !strings.Contains(subject, "Prod domain") || !strings.Contains(subject, "7 days") {
		t.Fatalf("want subject to name the monitor and say 7 days, got %q", subject)
	}
	if !strings.Contains(telegramMsg, "example.com") || !strings.Contains(telegramMsg, "7 days") {
		t.Fatalf("want telegram message to include the domain and day count, got %q", telegramMsg)
	}
	if !strings.Contains(emailHTML, "2026-01-08") {
		t.Fatalf("want email HTML to include the expiry date, got %q", emailHTML)
	}
}

// ─── pruneOldPings ─────────────────────────────────────────────────────────

func TestPruneOldPings(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	org := testOrg(t, queries, pool)
	mon := testCronMonitor(t, queries, org.ID, "every 1h")

	mustExecWorker(t, pool, "INSERT INTO cron_pings (monitor_id, received_at, source_ip) VALUES ($1, NOW() - INTERVAL '31 days', '1.1.1.1')", mon.ID)
	mustExecWorker(t, pool, "INSERT INTO cron_pings (monitor_id, received_at, source_ip) VALUES ($1, NOW() - INTERVAL '1 day', '1.1.1.2')", mon.ID)

	pruneOldPings(context.Background(), queries, testLogger())

	var remaining []string
	rows, err := pool.Query(context.Background(), "SELECT source_ip FROM cron_pings WHERE monitor_id = $1", mon.ID)
	if err != nil {
		t.Fatalf("query remaining pings: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err != nil {
			t.Fatalf("scan: %v", err)
		}
		remaining = append(remaining, ip)
	}
	if len(remaining) != 1 || remaining[0] != "1.1.1.2" {
		t.Fatalf("want only the recent ping (1.1.1.2) to survive, got %v", remaining)
	}
}

// A deploy restarts the worker several times a day, so it prunes at start
// rather than only after 24 h up.
func TestRunPrunesAtStart(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	org := testOrg(t, queries, pool)
	mon := testCronMonitor(t, queries, org.ID, "every 1h")
	mustExecWorker(t, pool, "INSERT INTO cron_pings (monitor_id, received_at, source_ip) VALUES ($1, NOW() - INTERVAL '31 days', '1.1.1.1')", mon.ID)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		Run(ctx, Notifiers{Queries: queries, Logger: testLogger()})
		close(done)
	}()
	defer func() {
		cancel()
		<-done
	}()

	deadline := time.Now().Add(5 * time.Second)
	for {
		var n int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM cron_pings WHERE monitor_id = $1", mon.ID).Scan(&n); err != nil {
			t.Fatalf("count pings: %v", err)
		}
		if n == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("want the 31-day-old ping pruned at start, still there after 5s")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func mustExecWorker(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func TestPruneOldStatusPageIncidents(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	org := testOrg(t, queries, pool)

	mustExecWorker(t, pool,
		"INSERT INTO status_page_incidents (org_id, title, severity, status, resolved_at) VALUES ($1, 'old resolved', 'minor', 'resolved', NOW() - INTERVAL '91 days')",
		org.ID)
	mustExecWorker(t, pool,
		"INSERT INTO status_page_incidents (org_id, title, severity, status, resolved_at) VALUES ($1, 'recent resolved', 'minor', 'resolved', NOW() - INTERVAL '1 day')",
		org.ID)
	mustExecWorker(t, pool,
		"INSERT INTO status_page_incidents (org_id, title, severity, status, created_at) VALUES ($1, 'old but still active', 'critical', 'investigating', NOW() - INTERVAL '200 days')",
		org.ID)

	pruneOldPings(context.Background(), queries, testLogger())

	var remaining []string
	rows, err := pool.Query(context.Background(), "SELECT title FROM status_page_incidents WHERE org_id = $1", org.ID)
	if err != nil {
		t.Fatalf("query remaining incidents: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			t.Fatalf("scan: %v", err)
		}
		remaining = append(remaining, title)
	}
	want := map[string]bool{"recent resolved": true, "old but still active": true}
	if len(remaining) != len(want) {
		t.Fatalf("want %d incidents to survive, got %v", len(want), remaining)
	}
	for _, title := range remaining {
		if !want[title] {
			t.Fatalf("unexpected surviving incident %q, want only %v", title, want)
		}
	}
}

// ─── checkPortMonitors / checkOnePortMonitor ──────────────────────────────

func TestCheckPortMonitors(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	tg := telegram.NewClient("")
	mailer := email.NewSender("")
	wh := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
	logger := testLogger()
	n := Notifiers{Queries: queries, Telegram: tg, Mailer: mailer, Webhook: wh, Logger: logger, TCPDialer: &net.Dialer{Timeout: 10 * time.Second}}

	t.Run("escalates to down after two consecutive failures, then recovers", func(t *testing.T) {
		host, port := freeTCPPort(t) // nothing listening yet — first checks fail

		org := testOrg(t, queries, pool)
		mon, err := queries.CreatePortMonitor(context.Background(), db.CreatePortMonitorParams{
			OrgID: org.ID, Name: "Port monitor", Host: host, Port: port,
			ExpectedState: db.PortExpectedStateOpen, IntervalMins: 10,
			MaxAlertsPerIncident: 3, AlertAfterNFailures: 1,
		})
		if err != nil {
			t.Fatalf("create port monitor: %v", err)
		}
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeEmail, map[string]string{"email": "a@b.com"})
		attachNotificationChannel(t, queries, channel.ID, "port", mon.ID)

		// First failure: recorded, but alert_after_n_failures=1 suppresses the alert.
		checkPortMonitors(context.Background(), n) // first failure: not counted until its recheck
		WaitForAlerts()
		forceDueNow(t, pool, "port_monitors", mon.ID)
		checkPortMonitors(context.Background(), n)
		WaitForAlerts()
		if status, failures := getPortRow(t, pool, mon.ID); status == "down" || failures != 1 {
			t.Fatalf("after 1st failure: want not-down with 1 consecutive failure, got status=%q failures=%d", status, failures)
		}

		// Second consecutive failure: trips down, opens an incident, alerts.
		forceDueNow(t, pool, "port_monitors", mon.ID)
		checkPortMonitors(context.Background(), n)
		WaitForAlerts()
		status, failures := getPortRow(t, pool, mon.ID)
		if status != "down" || failures != 2 {
			t.Fatalf("after 2nd failure: want down with 2 consecutive failures, got status=%q failures=%d", status, failures)
		}
		var alertCount int32
		var resolvedAt pgtype.Timestamptz
		if err := pool.QueryRow(context.Background(),
			"SELECT alert_count, resolved_at FROM port_incidents WHERE monitor_id = $1", mon.ID,
		).Scan(&alertCount, &resolvedAt); err != nil {
			t.Fatalf("query incident: %v", err)
		}
		if resolvedAt.Valid {
			t.Fatal("want an unresolved incident after going down")
		}
		if alertCount != 1 {
			t.Fatalf("want 1 alert delivered, got %d", alertCount)
		}

		// Recovery: start a listener on the exact same port, then recheck.
		_, _, closeFn := listenOnPort(t, host, port)
		defer closeFn()
		forceDueNow(t, pool, "port_monitors", mon.ID)
		checkPortMonitors(context.Background(), n)
		WaitForAlerts()
		status, failures = getPortRow(t, pool, mon.ID)
		if status != "up" || failures != 0 {
			t.Fatalf("after recovery: want up with 0 consecutive failures, got status=%q failures=%d", status, failures)
		}
		if err := pool.QueryRow(context.Background(),
			"SELECT resolved_at FROM port_incidents WHERE monitor_id = $1", mon.ID,
		).Scan(&resolvedAt); err != nil {
			t.Fatalf("query incident: %v", err)
		}
		if !resolvedAt.Valid {
			t.Fatal("want the incident resolved after recovery")
		}
	})

	t.Run("a failure that passes its recheck sends nothing and stays up", func(t *testing.T) {
		host, port := freeTCPPort(t) // nothing listening yet — the first check fails

		org := testOrg(t, queries, pool)
		mon := testPortMonitor(t, queries, org.ID, host, port, db.PortExpectedStateOpen)
		sent := webhookRecorder(t, queries, org.ID, "port", mon.ID)

		checkPortMonitors(context.Background(), n)
		WaitForAlerts()
		if status, failures := getPortRow(t, pool, mon.ID); status == "down" || failures != 0 {
			t.Fatalf("after an unconfirmed failure: want not-down with 0 failures, got status=%q failures=%d", status, failures)
		}
		_, _, closeFn := listenOnPort(t, host, port)
		defer closeFn()
		forceDueNow(t, pool, "port_monitors", mon.ID)
		checkPortMonitors(context.Background(), n)
		WaitForAlerts()
		if status, failures := getPortRow(t, pool, mon.ID); status != "up" || failures != 0 {
			t.Fatalf("after a passing recheck: want up with 0 failures, got status=%q failures=%d", status, failures)
		}
		if got := sent(); got != 0 {
			t.Fatalf("want no alert for a failure its recheck didn't confirm, got %d", got)
		}
	})

	t.Run("with alerts disabled, goes down and recovers without sending anything", func(t *testing.T) {
		host, port := freeTCPPort(t) // nothing listening yet — the first check fails

		org := testOrg(t, queries, pool)
		mon := testPortMonitor(t, queries, org.ID, host, port, db.PortExpectedStateOpen)
		disableAlerts(t, pool, "port_monitors", mon.ID)
		sent := webhookRecorder(t, queries, org.ID, "port", mon.ID)

		checkPortMonitors(context.Background(), n) // first failure: not counted until its recheck
		WaitForAlerts()
		forceDueNow(t, pool, "port_monitors", mon.ID)
		checkPortMonitors(context.Background(), n)
		WaitForAlerts()
		if status, _ := getPortRow(t, pool, mon.ID); status != "down" {
			t.Fatalf("want down after a failed check, got %q", status)
		}
		_, _, closeFn := listenOnPort(t, host, port)
		defer closeFn()
		forceDueNow(t, pool, "port_monitors", mon.ID)
		checkPortMonitors(context.Background(), n)
		WaitForAlerts()
		if status, _ := getPortRow(t, pool, mon.ID); status != "up" {
			t.Fatalf("want up after recovery, got %q", status)
		}
		if got := sent(); got != 0 {
			t.Fatalf("want no alerts with alerts disabled, got %d", got)
		}
	})

	t.Run("delivers a recovery webhook event with a non-zero downtime duration", func(t *testing.T) {
		host, port := freeTCPPort(t)

		var gotEvents []webhook.Event
		hookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var e webhook.Event
			_ = json.NewDecoder(r.Body).Decode(&e)
			gotEvents = append(gotEvents, e)
			w.WriteHeader(http.StatusOK)
		}))
		defer hookSrv.Close()

		org := testOrg(t, queries, pool)
		mon := testPortMonitor(t, queries, org.ID, host, port, db.PortExpectedStateOpen)
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeWebhook, map[string]string{"url": hookSrv.URL, "secret": "shh"})
		attachNotificationChannel(t, queries, channel.ID, "port", mon.ID)

		checkPortMonitors(context.Background(), n) // first failure: not counted until its recheck
		WaitForAlerts()
		forceDueNow(t, pool, "port_monitors", mon.ID)
		checkPortMonitors(context.Background(), n) // 1st failure trips down + webhook (alert_after_n_failures defaults to 0)
		WaitForAlerts()

		_, _, closeFn := listenOnPort(t, host, port)
		defer closeFn()
		forceDueNow(t, pool, "port_monitors", mon.ID)
		checkPortMonitors(context.Background(), n) // recovery + webhook
		WaitForAlerts()

		if len(gotEvents) != 2 {
			t.Fatalf("want 2 webhook events (down, recovery), got %d: %+v", len(gotEvents), gotEvents)
		}
		if gotEvents[0].EventType != "down" || gotEvents[0].Reason == "" {
			t.Fatalf("want a down event with a reason, got %+v", gotEvents[0])
		}
		if gotEvents[1].EventType != "recovery" || gotEvents[1].DowntimeDuration == "" {
			t.Fatalf("want a recovery event with a non-empty downtime duration, got %+v", gotEvents[1])
		}
	})

	t.Run("a closed-state monitor alerts when the port unexpectedly opens", func(t *testing.T) {
		host, port, closeFn := openTCPPort(t)
		defer closeFn()

		org := testOrg(t, queries, pool)
		mon := testPortMonitor(t, queries, org.ID, host, port, db.PortExpectedStateClosed)
		channel := testNotificationChannel(t, queries, org.ID, db.NotificationChannelTypeEmail, map[string]string{"email": "a@b.com"})
		attachNotificationChannel(t, queries, channel.ID, "port", mon.ID)

		checkPortMonitors(context.Background(), n) // first failure: not counted until its recheck
		WaitForAlerts()
		forceDueNow(t, pool, "port_monitors", mon.ID)
		checkPortMonitors(context.Background(), n)
		WaitForAlerts()

		status, _ := getPortRow(t, pool, mon.ID)
		if status != "down" {
			t.Fatalf("want down when a closed-state monitor's port is unexpectedly open, got %q", status)
		}
		var reason string
		if err := pool.QueryRow(context.Background(),
			"SELECT failure_reason FROM port_checks WHERE monitor_id = $1", mon.ID,
		).Scan(&reason); err != nil {
			t.Fatalf("query check: %v", err)
		}
		if reason != "port is unexpectedly open" {
			t.Fatalf("want the unexpectedly-open reason recorded, got %q", reason)
		}
	})

	t.Run("records a check row for every poll", func(t *testing.T) {
		host, port, closeFn := openTCPPort(t)
		defer closeFn()

		org := testOrg(t, queries, pool)
		mon := testPortMonitor(t, queries, org.ID, host, port, db.PortExpectedStateOpen)
		checkPortMonitors(context.Background(), n)
		WaitForAlerts()

		var count int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM port_checks WHERE monitor_id = $1", mon.ID).Scan(&count); err != nil {
			t.Fatalf("count checks: %v", err)
		}
		if count != 1 {
			t.Fatalf("want 1 check recorded, got %d", count)
		}
	})

	t.Run("a monitor under an active maintenance window is excluded", func(t *testing.T) {
		host, port := freeTCPPort(t)

		org := testOrg(t, queries, pool)
		mon := testPortMonitor(t, queries, org.ID, host, port, db.PortExpectedStateOpen)
		var windowID uuid.UUID
		if err := pool.QueryRow(context.Background(),
			"INSERT INTO maintenance_windows (org_id, title, message, starts_at) VALUES ($1, 'Scheduled', '', NOW() - INTERVAL '1 minute') RETURNING id",
			org.ID,
		).Scan(&windowID); err != nil {
			t.Fatalf("seed maintenance window: %v", err)
		}
		mustExecWorker(t, pool, "INSERT INTO maintenance_window_monitors (window_id, monitor_type, monitor_id) VALUES ($1, 'port', $2)", windowID, mon.ID)

		checkPortMonitors(context.Background(), n)
		WaitForAlerts()

		var count int
		if err := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM port_checks WHERE monitor_id = $1", mon.ID).Scan(&count); err != nil {
			t.Fatalf("count checks: %v", err)
		}
		if count != 0 {
			t.Fatalf("want no check performed under maintenance, got %d", count)
		}
	})
}

func TestPerformTCPCheck(t *testing.T) {
	host, openPort, closeFn := openTCPPort(t)
	defer closeFn()
	_, closedPort := freeTCPPort(t)

	t.Run("expected open + reachable port is up", func(t *testing.T) {
		_, isUp, reason := performTCPCheck(db.PortMonitor{Host: host, Port: openPort, ExpectedState: db.PortExpectedStateOpen}, &net.Dialer{Timeout: 10 * time.Second})
		if !isUp || reason != "" {
			t.Fatalf("want (up, \"\"), got (%v, %q)", isUp, reason)
		}
	})

	t.Run("expected open + unreachable port is down", func(t *testing.T) {
		_, isUp, reason := performTCPCheck(db.PortMonitor{Host: host, Port: closedPort, ExpectedState: db.PortExpectedStateOpen}, &net.Dialer{Timeout: 10 * time.Second})
		if isUp || reason != "connection refused / timeout" {
			t.Fatalf("want (down, connection refused / timeout), got (%v, %q)", isUp, reason)
		}
	})

	t.Run("expected closed + reachable port is down (unexpectedly open)", func(t *testing.T) {
		_, isUp, reason := performTCPCheck(db.PortMonitor{Host: host, Port: openPort, ExpectedState: db.PortExpectedStateClosed}, &net.Dialer{Timeout: 10 * time.Second})
		if isUp || reason != "port is unexpectedly open" {
			t.Fatalf("want (down, port is unexpectedly open), got (%v, %q)", isUp, reason)
		}
	})

	t.Run("expected closed + unreachable port is up (matches expectation)", func(t *testing.T) {
		_, isUp, reason := performTCPCheck(db.PortMonitor{Host: host, Port: closedPort, ExpectedState: db.PortExpectedStateClosed}, &net.Dialer{Timeout: 10 * time.Second})
		if !isUp || reason != "" {
			t.Fatalf("want (up, \"\"), got (%v, %q)", isUp, reason)
		}
	})
}

func TestBuildPortDownAlert(t *testing.T) {
	t.Run("open state reads as a down service", func(t *testing.T) {
		alert := buildPortDownAlert(db.PortMonitor{Name: "DB", Host: "db.internal", Port: 5432, ExpectedState: db.PortExpectedStateOpen}, "connection refused / timeout")
		if !strings.Contains(alert.Telegram, "is down") {
			t.Fatalf("want 'is down' in open-state alert, got %q", alert.Telegram)
		}
	})

	t.Run("closed state reads as unexpectedly open, not down", func(t *testing.T) {
		alert := buildPortDownAlert(db.PortMonitor{Name: "DB", Host: "db.internal", Port: 5432, ExpectedState: db.PortExpectedStateClosed}, "port is unexpectedly open")
		if !strings.Contains(alert.Telegram, "unexpectedly open") {
			t.Fatalf("want 'unexpectedly open' in closed-state alert, got %q", alert.Telegram)
		}
		if strings.Contains(alert.Telegram, "is down") {
			t.Fatalf("want closed-state alert to avoid 'is down' phrasing, got %q", alert.Telegram)
		}
	})
}

// failIncidentWrites makes every op ("INSERT" or "UPDATE") of monitorID's
// rows in table fail, as a dropped connection would, until the returned func
// lifts it. The trigger matches one monitor only, so tests in other packages
// sharing the database still write their incidents.
func failIncidentWrites(t *testing.T, pool *pgxpool.Pool, op, table string, monitorID uuid.UUID) func() {
	t.Helper()
	return failWrites(t, pool, op, table, "monitor_id", monitorID)
}

// failWrites makes every op of table's rows whose column is id fail, until
// the returned func lifts it.
func failWrites(t *testing.T, pool *pgxpool.Pool, op, table, column string, id uuid.UUID) func() {
	t.Helper()
	name := "fail_" + strings.ToLower(op) + "_" + strings.ReplaceAll(id.String(), "-", "")
	mustExecWorker(t, pool, fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.%s = '%s' THEN RAISE EXCEPTION 'injected failure'; END IF;
  RETURN NEW;
END $$`, name, column, id))
	mustExecWorker(t, pool, fmt.Sprintf("CREATE TRIGGER %s BEFORE %s ON %s FOR EACH ROW EXECUTE FUNCTION %s()", name, op, table, name))
	lifted := false
	lift := func() {
		if lifted {
			return
		}
		lifted = true
		mustExecWorker(t, pool, fmt.Sprintf("DROP TRIGGER %s ON %s", name, table))
		mustExecWorker(t, pool, fmt.Sprintf("DROP FUNCTION %s()", name))
	}
	t.Cleanup(lift)
	return lift
}

// Two checks of one failing monitor, as from the two processes running during
// a deploy, each read it before either marked it down: one incident opens and
// one down alert goes out (PRD alert-delivery).
func TestIncidentOpensOnce(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	wh := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
	n := Notifiers{Queries: queries, Telegram: telegram.NewClient(""), Mailer: email.NewSender(""), Webhook: wh, Logger: testLogger(),
		HTTPClient: &http.Client{Timeout: 10 * time.Second}}

	t.Run("uptime", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()
		org := testOrg(t, queries, pool)
		mon := testUptimeMonitor(t, queries, org.ID, srv.URL)
		sent := webhookRecorder(t, queries, org.ID, "uptime", mon.ID)
		checkUptimeMonitors(context.Background(), n) // the first failure is only rechecked

		stale, err := queries.GetUptimeMonitor(context.Background(), db.GetUptimeMonitorParams{ID: mon.ID, OrgID: org.ID})
		if err != nil {
			t.Fatalf("read monitor: %v", err)
		}
		checkOneUptimeMonitor(context.Background(), n, stale)
		checkOneUptimeMonitor(context.Background(), n, stale)
		WaitForAlerts()
		if open := openIncidents(t, pool, "uptime_incidents", mon.ID); open != 1 {
			t.Fatalf("want 1 open incident, got %d", open)
		}
		if sent() != 1 {
			t.Fatalf("want 1 down alert, got %d", sent())
		}
	})

	t.Run("cron", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		sent := webhookRecorder(t, queries, org.ID, "cron", mon.ID)
		mustExecWorker(t, pool, "UPDATE cron_monitors SET status = 'up', next_ping_at = NOW() - INTERVAL '1 minute' WHERE id = $1", mon.ID)

		stale, err := queries.GetCronMonitor(context.Background(), db.GetCronMonitorParams{ID: mon.ID, OrgID: org.ID})
		if err != nil {
			t.Fatalf("read monitor: %v", err)
		}
		processOverdueMonitor(context.Background(), n, stale)
		processOverdueMonitor(context.Background(), n, stale)
		WaitForAlerts()
		if open := openIncidents(t, pool, "cron_incidents", mon.ID); open != 1 {
			t.Fatalf("want 1 open incident, got %d", open)
		}
		if sent() != 1 {
			t.Fatalf("want 1 down alert, got %d", sent())
		}
	})

	t.Run("the database refuses a second open incident", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testUptimeMonitor(t, queries, org.ID, "https://example.com")
		mustExecWorker(t, pool, "INSERT INTO uptime_incidents (monitor_id) VALUES ($1)", mon.ID)
		if _, err := pool.Exec(context.Background(), "INSERT INTO uptime_incidents (monitor_id) VALUES ($1)", mon.ID); err == nil {
			t.Fatal("want a second open incident for one monitor refused")
		}
	})
}

// A check that finishes after its monitor was paused writes nothing to the
// monitor and its incidents, and sends no alert (PRD alert-delivery): the
// pause would otherwise be overwritten and the monitor silently resume.
func TestCheckFinishingAfterPause(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	wh := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})

	// pauseDuring is set by each case to pause its monitor while its check runs.
	var pauseDuring atomic.Pointer[func()]
	during := func() {
		if f := pauseDuring.Load(); f != nil {
			(*f)()
		}
	}
	var passing atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		during()
		if !passing.Load() {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()
	openHost, openPort, closeFn := openTCPPort(t)
	defer closeFn()
	closedHost, closedPort := freeTCPPort(t)
	dnsGood, dnsBad := fakeDNSResolver(t, []net.IP{net.ParseIP("192.0.2.1")}), fakeDNSResolver(t, []net.IP{net.ParseIP("192.0.2.2")})
	n := Notifiers{Queries: queries, Telegram: telegram.NewClient(""), Mailer: email.NewSender(""), Webhook: wh, Logger: testLogger(),
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
		TCPDialer: &net.Dialer{Timeout: 10 * time.Second, Control: func(string, string, syscall.RawConn) error {
			during()
			return nil
		}},
		DNSResolver: &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			during()
			if passing.Load() {
				return dnsGood.Dial(ctx, network, address)
			}
			return dnsBad.Dial(ctx, network, address)
		}},
	}

	cases := []struct {
		monitorType, monitorTable, incidentTable string
		create                                   func(t *testing.T, orgID uuid.UUID, pass bool) uuid.UUID
		check                                    func()
	}{
		{"uptime", "uptime_monitors", "uptime_incidents", func(t *testing.T, orgID uuid.UUID, _ bool) uuid.UUID {
			return testUptimeMonitor(t, queries, orgID, srv.URL).ID
		}, func() { checkUptimeMonitors(context.Background(), n) }},
		{"port", "port_monitors", "port_incidents", func(t *testing.T, orgID uuid.UUID, pass bool) uuid.UUID {
			if pass {
				return testPortMonitor(t, queries, orgID, openHost, openPort, db.PortExpectedStateOpen).ID
			}
			return testPortMonitor(t, queries, orgID, closedHost, closedPort, db.PortExpectedStateOpen).ID
		}, func() { checkPortMonitors(context.Background(), n) }},
		{"dns", "dns_monitors", "dns_incidents", func(t *testing.T, orgID uuid.UUID, _ bool) uuid.UUID {
			return testDNSMonitor(t, queries, orgID, "example.com", "192.0.2.1").ID
		}, func() { checkDNSMonitors(context.Background(), n) }},
	}
	for _, tc := range cases {
		row := func(t *testing.T, id uuid.UUID) (status string, failures int32) {
			t.Helper()
			if err := pool.QueryRow(context.Background(),
				"SELECT status, consecutive_failures FROM "+tc.monitorTable+" WHERE id = $1", id,
			).Scan(&status, &failures); err != nil {
				t.Fatalf("read monitor: %v", err)
			}
			return
		}
		for _, pass := range []bool{true, false} {
			name := tc.monitorType + ": a failing check"
			if pass {
				name = tc.monitorType + ": a passing check on a down monitor"
			}
			t.Run(name, func(t *testing.T) {
				org := testOrg(t, queries, pool)
				id := tc.create(t, org.ID, pass)
				sent := webhookRecorder(t, queries, org.ID, tc.monitorType, id)
				if pass {
					seedOpenIncident(t, pool, tc.monitorTable, tc.incidentTable, id, "down")
				} else {
					// One failure already counted, so this one would open an incident.
					mustExecWorker(t, pool, "UPDATE "+tc.monitorTable+" SET status = 'up', consecutive_failures = 1 WHERE id = $1", id)
				}
				pause := func() {
					mustExecWorker(t, pool, "UPDATE "+tc.monitorTable+" SET status = 'paused' WHERE id = $1", id)
					mustExecWorker(t, pool, "UPDATE "+tc.incidentTable+" SET resolved_at = NOW() WHERE monitor_id = $1 AND resolved_at IS NULL", id)
				}
				var once sync.Once
				pauseOnce := func() { once.Do(pause) }
				passing.Store(pass)
				pauseDuring.Store(&pauseOnce)
				defer pauseDuring.Store(nil)

				tc.check()
				WaitForAlerts()
				status, failures := row(t, id)
				if status != "paused" {
					t.Fatalf("want the monitor still paused, got %q", status)
				}
				if !pass && failures != 1 {
					t.Fatalf("want its failure count left at 1, got %d", failures)
				}
				if open := openIncidents(t, pool, tc.incidentTable, id); open != 0 {
					t.Fatalf("want no open incident, got %d", open)
				}
				if sent() != 0 {
					t.Fatalf("want no alert, got %d", sent())
				}
			})
		}
	}
}

// An SSL or domain check alerts only once its result is written, and not at
// all after a pause (PRD alert-delivery): an alert sent without the write
// would go out again on every tick while the write keeps failing.
func TestExpiryCheckAlertsOnlyOnceWritten(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	expiresAt := time.Now().Add(20 * 24 * time.Hour).UTC().Truncate(time.Second)
	rdapSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"events": [{"eventAction": "expiration", "eventDate": %q}]}`, expiresAt.Format(time.RFC3339))
	}))
	defer rdapSrv.Close()
	n := Notifiers{Queries: queries, Telegram: telegram.NewClient(""), Mailer: email.NewSender(""), Logger: testLogger(),
		Webhook: webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second}),
		RDAP:    rdap.NewClientWithHTTPClient(rdapSrv.Client(), rdapSrv.URL+"/domain/")}

	// Each case's monitor alerts on its next check: an SSL error after one
	// already shown (no recheck), a domain's 30-day warning.
	cases := []struct {
		monitorType, table string
		create             func(t *testing.T, orgID uuid.UUID) uuid.UUID
		check              func()
		checkStale         func(id, orgID uuid.UUID) // checks the monitor as read before a pause
	}{
		{"ssl", "ssl_monitors", func(t *testing.T, orgID uuid.UUID) uuid.UUID {
			id := testSSLMonitor(t, queries, orgID, "this-host-does-not-exist.invalid").ID
			mustExecWorker(t, pool, "UPDATE ssl_monitors SET status = 'error', consecutive_failures = 1 WHERE id = $1", id)
			return id
		}, func() { checkSSLMonitors(context.Background(), n) }, func(id, orgID uuid.UUID) {
			m, err := queries.GetSSLMonitor(context.Background(), db.GetSSLMonitorParams{ID: id, OrgID: orgID})
			if err != nil {
				t.Fatalf("read monitor: %v", err)
			}
			mustExecWorker(t, pool, "UPDATE ssl_monitors SET status = 'paused' WHERE id = $1", id)
			checkOneSSLMonitor(context.Background(), n, m)
		}},
		{"domain", "domain_monitors", func(t *testing.T, orgID uuid.UUID) uuid.UUID {
			return testDomainMonitor(t, queries, orgID, "example.com").ID
		}, func() { checkDomainMonitors(context.Background(), n) }, func(id, orgID uuid.UUID) {
			m, err := queries.GetDomainMonitor(context.Background(), db.GetDomainMonitorParams{ID: id, OrgID: orgID})
			if err != nil {
				t.Fatalf("read monitor: %v", err)
			}
			mustExecWorker(t, pool, "UPDATE domain_monitors SET status = 'paused' WHERE id = $1", id)
			checkOneDomainMonitor(context.Background(), n, m)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.monitorType+": a failed write sends no alert, the next tick checks again", func(t *testing.T) {
			org := testOrg(t, queries, pool)
			id := tc.create(t, org.ID)
			sent := webhookRecorder(t, queries, org.ID, tc.monitorType, id)
			lift := failWrites(t, pool, "UPDATE", tc.table, "id", id)

			tc.check()
			WaitForAlerts()
			tc.check()
			WaitForAlerts()
			if sent() != 0 {
				t.Fatalf("want no alert while the result can't be written, got %d", sent())
			}

			lift()
			tc.check()
			WaitForAlerts()
			if sent() != 1 {
				t.Fatalf("want one alert once the write succeeds, got %d", sent())
			}
		})

		t.Run(tc.monitorType+": a check that finishes after a pause writes nothing and sends no alert", func(t *testing.T) {
			org := testOrg(t, queries, pool)
			id := tc.create(t, org.ID)
			sent := webhookRecorder(t, queries, org.ID, tc.monitorType, id)

			tc.checkStale(id, org.ID)
			WaitForAlerts()
			var status string
			if err := pool.QueryRow(context.Background(), "SELECT status FROM "+tc.table+" WHERE id = $1", id).Scan(&status); err != nil {
				t.Fatalf("read status: %v", err)
			}
			if status != "paused" {
				t.Fatalf("want the monitor still paused, got %q", status)
			}
			if sent() != 0 {
				t.Fatalf("want no alert, got %d", sent())
			}
		})
	}
}

// seedOpenIncident puts monitorID in status with an open incident started 10
// minutes ago whose down alert was delivered, so no retry sends it again.
func seedOpenIncident(t *testing.T, pool *pgxpool.Pool, monitorTable, incidentTable string, monitorID uuid.UUID, status string) {
	t.Helper()
	mustExecWorker(t, pool, "UPDATE "+monitorTable+" SET status = $2 WHERE id = $1", monitorID, status)
	mustExecWorker(t, pool, "INSERT INTO "+incidentTable+" (monitor_id, started_at, alert_count) VALUES ($1, NOW() - INTERVAL '10 minutes', 1)", monitorID)
}

func openIncidents(t *testing.T, pool *pgxpool.Pool, incidentTable string, monitorID uuid.UUID) int {
	t.Helper()
	var open int
	if err := pool.QueryRow(context.Background(),
		"SELECT COUNT(*) FROM "+incidentTable+" WHERE monitor_id = $1 AND resolved_at IS NULL", monitorID,
	).Scan(&open); err != nil {
		t.Fatalf("count open incidents: %v", err)
	}
	return open
}

// A passing check marks the monitor up and resolves its incident together, or
// neither (PRD alert-delivery): up with an open incident never resolves it, and
// sends no recovery.
func TestRecoveryResolvesIncidentAtomically(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	wh := webhook.NewClientWithHTTPClient(&http.Client{Timeout: 10 * time.Second})
	n := Notifiers{Queries: queries, Telegram: telegram.NewClient(""), Mailer: email.NewSender(""), Webhook: wh, Logger: testLogger(),
		HTTPClient: &http.Client{Timeout: 10 * time.Second}, TCPDialer: &net.Dialer{Timeout: 10 * time.Second}}

	okServer := func(t *testing.T) string {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		t.Cleanup(srv.Close)
		return srv.URL
	}
	cases := []struct {
		name, monitorTable, incidentTable, monitorType string
		create                                         func(t *testing.T, orgID uuid.UUID) uuid.UUID
		check                                          func()
	}{
		{"uptime", "uptime_monitors", "uptime_incidents", "uptime", func(t *testing.T, orgID uuid.UUID) uuid.UUID {
			return testUptimeMonitor(t, queries, orgID, okServer(t)).ID
		}, func() { checkUptimeMonitors(context.Background(), n) }},
		{"port", "port_monitors", "port_incidents", "port", func(t *testing.T, orgID uuid.UUID) uuid.UUID {
			host, port, closeFn := openTCPPort(t)
			t.Cleanup(closeFn)
			return testPortMonitor(t, queries, orgID, host, port, db.PortExpectedStateOpen).ID
		}, func() { checkPortMonitors(context.Background(), n) }},
	}
	for _, tc := range cases {
		status := func(t *testing.T, id uuid.UUID) string {
			var s string
			if err := pool.QueryRow(context.Background(), "SELECT status FROM "+tc.monitorTable+" WHERE id = $1", id).Scan(&s); err != nil {
				t.Fatalf("read status: %v", err)
			}
			return s
		}

		t.Run(tc.name+": a failed resolve leaves the monitor down, the next check recovers it", func(t *testing.T) {
			org := testOrg(t, queries, pool)
			id := tc.create(t, org.ID)
			sent := webhookRecorder(t, queries, org.ID, tc.monitorType, id)
			seedOpenIncident(t, pool, tc.monitorTable, tc.incidentTable, id, "down")
			lift := failIncidentWrites(t, pool, "UPDATE", tc.incidentTable, id)

			tc.check()
			WaitForAlerts()
			if got := status(t, id); got != "down" {
				t.Fatalf("want the monitor still down when its incident failed to resolve, got %q", got)
			}
			if sent() != 0 {
				t.Fatalf("want no recovery alert, got %d", sent())
			}

			lift()
			forceDueNow(t, pool, tc.monitorTable, id)
			tc.check()
			WaitForAlerts()
			if got := status(t, id); got != "up" {
				t.Fatalf("want up on the next passing check, got %q", got)
			}
			if open := openIncidents(t, pool, tc.incidentTable, id); open != 0 {
				t.Fatalf("want the incident resolved, %d open", open)
			}
			if sent() != 1 {
				t.Fatalf("want 1 recovery alert, got %d", sent())
			}
		})

		t.Run(tc.name+": a passing check silently resolves an incident left open on a monitor that is up", func(t *testing.T) {
			org := testOrg(t, queries, pool)
			id := tc.create(t, org.ID)
			sent := webhookRecorder(t, queries, org.ID, tc.monitorType, id)
			seedOpenIncident(t, pool, tc.monitorTable, tc.incidentTable, id, "up")

			tc.check()
			WaitForAlerts()
			if open := openIncidents(t, pool, tc.incidentTable, id); open != 0 {
				t.Fatalf("want the stray incident resolved, %d open", open)
			}
			// Its downtime is unknown, so a recovery would mislead.
			if sent() != 0 {
				t.Fatalf("want no recovery alert, got %d", sent())
			}
		})
	}
}

// A monitor goes down and opens its incident together, or not at all: down
// without an incident would skip every later check and never alert.
func TestGoingDownOpensIncidentAtomically(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)
	n := Notifiers{Queries: queries, Telegram: telegram.NewClient(""), Mailer: email.NewSender(""), Webhook: webhook.NewClient(), Logger: testLogger(), HTTPClient: &http.Client{Timeout: 10 * time.Second}}

	t.Run("uptime", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()
		org := testOrg(t, queries, pool)
		mon := testUptimeMonitor(t, queries, org.ID, srv.URL)
		lift := failIncidentWrites(t, pool, "INSERT", "uptime_incidents", mon.ID)

		// The first failure is only rechecked; the recheck is the one that goes down.
		checkUptimeMonitors(context.Background(), n)
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		if status, _ := getUptimeRow(t, pool, mon.ID); status == "down" {
			t.Fatal("want the monitor not down when its incident failed to open")
		}

		lift()
		forceDueNow(t, pool, "uptime_monitors", mon.ID)
		checkUptimeMonitors(context.Background(), n)
		WaitForAlerts()
		if status, _ := getUptimeRow(t, pool, mon.ID); status != "down" {
			t.Fatalf("want down on the next failing check, got %q", status)
		}
		var open int
		if err := pool.QueryRow(context.Background(),
			"SELECT COUNT(*) FROM uptime_incidents WHERE monitor_id = $1 AND resolved_at IS NULL", mon.ID,
		).Scan(&open); err != nil {
			t.Fatalf("query incidents: %v", err)
		}
		if open != 1 {
			t.Fatalf("want 1 open incident, got %d", open)
		}
	})

	t.Run("cron", func(t *testing.T) {
		org := testOrg(t, queries, pool)
		mon := testCronMonitor(t, queries, org.ID, "every 1h")
		mustExecWorker(t, pool, "UPDATE cron_monitors SET status = 'up', next_ping_at = NOW() - INTERVAL '1 hour' WHERE id = $1", mon.ID)
		lift := failIncidentWrites(t, pool, "INSERT", "cron_incidents", mon.ID)

		checkOverdue(context.Background(), n)
		WaitForAlerts()
		if status := getCronStatus(t, pool, mon.ID); status == "down" {
			t.Fatal("want the monitor not down when its incident failed to open")
		}

		lift()
		checkOverdue(context.Background(), n)
		WaitForAlerts()
		if status := getCronStatus(t, pool, mon.ID); status != "down" {
			t.Fatalf("want down on the next overdue check, got %q", status)
		}
		var open int
		if err := pool.QueryRow(context.Background(),
			"SELECT COUNT(*) FROM cron_incidents WHERE monitor_id = $1 AND resolved_at IS NULL", mon.ID,
		).Scan(&open); err != nil {
			t.Fatalf("query incidents: %v", err)
		}
		if open != 1 {
			t.Fatalf("want 1 open incident, got %d", open)
		}
	})
}

// panickingTransport stands in for any bug a check could hit on a monitor's
// response.
type panickingTransport struct{}

func (panickingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	panic("injected panic")
}

// One monitor's check or alert panicking must not crash the process, which
// would stop every other monitor's checks and alerts with it.
func TestPanic_StaysInItsMonitor(t *testing.T) {
	pool := testPool(t)
	queries := db.New(pool)

	t.Run("a check that panics leaves the tick running", func(t *testing.T) {
		n := Notifiers{Queries: queries, Telegram: telegram.NewClient(""), Mailer: email.NewSender(""), Webhook: webhook.NewClient(), Logger: testLogger(),
			HTTPClient: &http.Client{Transport: panickingTransport{}}}
		org := testOrg(t, queries, pool)
		testUptimeMonitor(t, queries, org.ID, "http://example.invalid")

		checkUptimeMonitors(context.Background(), n)
	})

	t.Run("an alert that panics still counts as finished", func(t *testing.T) {
		GoAlert(context.Background(), func(context.Context) { panic("injected panic") })
		WaitForAlerts()
	})
}

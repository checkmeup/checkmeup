package handler

// Integration tests for the MCP server (mcp.go, PRD mcp-server). Each test
// sends a raw JSON-RPC tools/call POST, as an MCP client does, through the
// real RequireAPIKey middleware, against a real Postgres (ADR testing).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/config"
	"github.com/checkmeup/checkmeup/internal/db"
	apimiddleware "github.com/checkmeup/checkmeup/internal/middleware"
)

func testMCPHandler(t *testing.T, pool *pgxpool.Pool) http.Handler {
	t.Helper()
	cfg := &config.Config{Env: "development", BaseURL: "http://localhost:8080"}
	return apimiddleware.RequireAPIKey(db.New(pool))(NewMCPHandler(cfg, pool, "test-version"))
}

// createScopedAPIKey inserts an active key of the given scope for orgID and
// returns the raw key to send as X-API-Key.
func createScopedAPIKey(t *testing.T, pool *pgxpool.Pool, orgID string, scope db.ApiKeyScope) string {
	t.Helper()
	raw := "cmu_live_" + uuid.NewString()
	sum := sha256.Sum256([]byte(raw))
	mustExec(t, pool, `INSERT INTO api_keys (org_id, key_hash, key_prefix, label, scope) VALUES ($1, $2, $3, '', $4)`,
		orgID, hex.EncodeToString(sum[:]), raw[:16], scope)
	return raw
}

type mcpToolResult struct {
	IsError bool `json:"isError"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StructuredContent json.RawMessage `json:"structuredContent"`
}

func (r mcpToolResult) text() string {
	var parts []string
	for _, c := range r.Content {
		parts = append(parts, c.Text)
	}
	return strings.Join(parts, "\n")
}

// callMCPTool sends one tools/call request and returns its result, failing
// the test on anything but a JSON-RPC result.
func callMCPTool(t *testing.T, h http.Handler, rawKey, tool string, args any) mcpToolResult {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": tool, "arguments": args},
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("X-API-Key", rawKey)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("%s: want 200, got %d: %s", tool, w.Code, w.Body.String())
	}
	var resp struct {
		Result *mcpToolResult   `json:"result"`
		Error  *json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("%s: decode response: %v (body=%s)", tool, err, w.Body.String())
	}
	if resp.Result == nil {
		t.Fatalf("%s: no result: %s", tool, w.Body.String())
	}
	return *resp.Result
}

// structured decodes a successful tool result's structured content.
func structured[T any](t *testing.T, r mcpToolResult) T {
	t.Helper()
	if r.IsError {
		t.Fatalf("tool error: %s", r.text())
	}
	var v T
	if err := json.Unmarshal(r.StructuredContent, &v); err != nil {
		t.Fatalf("decode structured content: %v (%s)", err, r.StructuredContent)
	}
	return v
}

// assertToolError fails unless r is a tool error whose text holds want.
func assertToolError(t *testing.T, r mcpToolResult, want string) {
	t.Helper()
	if !r.IsError {
		t.Fatalf("want a tool error saying %q, got a result: %s", want, r.StructuredContent)
	}
	if !strings.Contains(r.text(), want) {
		t.Fatalf("tool error = %q, want it to say %q", r.text(), want)
	}
}

func countOrgMonitors(t *testing.T, pool *pgxpool.Pool, orgID string) int {
	t.Helper()
	n, err := db.New(pool).CountOrgMonitors(context.Background(), uuid.MustParse(orgID))
	if err != nil {
		t.Fatalf("count monitors: %v", err)
	}
	return int(n)
}

func countOrgProjects(t *testing.T, pool *pgxpool.Pool, orgID string) int {
	t.Helper()
	n, err := db.New(pool).CountProjects(context.Background(), uuid.MustParse(orgID))
	if err != nil {
		t.Fatalf("count projects: %v", err)
	}
	return int(n)
}

type mcpMonitorSummary struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Status  string  `json:"status"`
	Project *string `json:"project"`
}

func TestMCPListMonitors_ReturnsEveryMonitorOfTheKeysOrgAndNoneOfAnothers(t *testing.T) {
	auth, h, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	other := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)

	cron := createCronMonitor(t, h, user.access, "Nightly backup")
	createUptimeMonitor(t, h, user.access, "Homepage")
	createSSLMonitor(t, h, user.access, "Certificate")
	createDomainMonitor(t, h, user.access, "Domain")
	createPortMonitor(t, h, user.access, "Postgres port")
	createDNSMonitor(t, h, user.access, "DNS record")
	createCronMonitor(t, h, other.access, "Another org's job")

	var projectID string
	if err := pool.QueryRow(context.Background(), `INSERT INTO projects (org_id, name) VALUES ($1, 'Acme') RETURNING id`, user.resp.OrgID).Scan(&projectID); err != nil {
		t.Fatalf("insert project: %v", err)
	}
	mustExec(t, pool, `UPDATE cron_monitors SET project_id = $1, status = 'up' WHERE id = $2`, projectID, cron.ID)

	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadOnly)
	got := structured[struct {
		Monitors []mcpMonitorSummary `json:"monitors"`
	}](t, callMCPTool(t, mcp, key, "list_monitors", map[string]any{})).Monitors

	want := map[string]mcpMonitorSummary{
		"Nightly backup": {Type: "cron", Status: "up", Project: &[]string{"Acme"}[0]},
		"Homepage":       {Type: "uptime", Status: "waiting"},
		"Certificate":    {Type: "ssl", Status: "waiting"},
		"Domain":         {Type: "domain", Status: "waiting"},
		"Postgres port":  {Type: "port", Status: "waiting"},
		"DNS record":     {Type: "dns", Status: "waiting"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d monitors, want %d: %+v", len(got), len(want), got)
	}
	for _, m := range got {
		w, ok := want[m.Name]
		if !ok {
			t.Fatalf("unexpected monitor %+v", m)
		}
		if _, err := uuid.Parse(m.ID); err != nil {
			t.Fatalf("%s: id %q is not a UUID", m.Name, m.ID)
		}
		if m.Type != w.Type || m.Status != w.Status {
			t.Fatalf("%s: type %q status %q, want %q %q", m.Name, m.Type, m.Status, w.Type, w.Status)
		}
		if (m.Project == nil) != (w.Project == nil) || (m.Project != nil && *m.Project != *w.Project) {
			t.Fatalf("%s: project %v, want %v", m.Name, m.Project, w.Project)
		}
	}
}

func TestMCPGetMonitor_UptimeMatchesThePublicStatusEndpoint(t *testing.T) {
	auth, h, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	monitor := createUptimeMonitor(t, h, user.access, "Homepage")
	mustExec(t, pool, `UPDATE uptime_monitors SET status = 'down', last_checked_at = $1 WHERE id = $2`,
		time.Date(2026, 12, 1, 10, 30, 0, 0, time.UTC), monitor.ID)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadOnly)

	rest := doPublicStatusRequest(t, pool, h.GetUptimeStatus, key, monitor.ID)
	if rest.Code != http.StatusOK {
		t.Fatalf("public status: want 200, got %d: %s", rest.Code, rest.Body.String())
	}
	want := decodeBody[map[string]any](t, rest)
	got := structured[map[string]any](t, callMCPTool(t, mcp, key, "get_monitor", map[string]any{"type": "uptime", "id": monitor.ID}))

	wantJSON, _ := json.Marshal(want)
	gotJSON, _ := json.Marshal(got)
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("get_monitor = %s, want the public status endpoint's %s", gotJSON, wantJSON)
	}
	if got["status"] != "down" || got["lastCheckedAt"] != "2026-12-01T10:30:00Z" {
		t.Fatalf("get_monitor = %s, want status down checked at 2026-12-01T10:30:00Z", gotJSON)
	}
}

func TestMCPGetMonitor_AnotherOrgsMonitorIsNotFound(t *testing.T) {
	auth, h, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	other := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	monitor := createUptimeMonitor(t, h, other.access, "Not yours")
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadOnly)

	assertToolError(t, callMCPTool(t, mcp, key, "get_monitor", map[string]any{"type": "uptime", "id": monitor.ID}), "monitor not found")
}

func TestMCPCreateUptimeMonitor_DefaultsNameIntervalAndChannels(t *testing.T) {
	auth, _, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	channel, err := db.New(pool).CreateNotificationChannel(context.Background(), db.CreateNotificationChannelParams{
		OrgID: uuid.MustParse(user.resp.OrgID), Type: db.NotificationChannelTypeEmail, Name: "Ops",
		Config: []byte(`{"email":"ops@example.com"}`),
	})
	if err != nil {
		t.Fatalf("create channel: %v", err)
	}
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadWrite)

	created := structured[monitorRef](t, callMCPTool(t, mcp, key, "create_uptime_monitor", map[string]any{"url": "https://example.com"}))

	m, err := db.New(pool).GetUptimeMonitor(context.Background(), db.GetUptimeMonitorParams{
		ID: uuid.MustParse(created.ID), OrgID: uuid.MustParse(user.resp.OrgID),
	})
	if err != nil {
		t.Fatalf("read the created monitor in the key's org: %v", err)
	}
	if m.Name != "example.com" || m.IntervalMins != 10 || m.Url != "https://example.com" {
		t.Fatalf("monitor = name %q interval %d url %q, want example.com, 10, https://example.com", m.Name, m.IntervalMins, m.Url)
	}
	if string(m.HttpMethod) != "GET" || m.MaxResponseTimeMs != 10000 || len(m.AcceptedStatusCodes) != 1 || m.AcceptedStatusCodes[0] != 200 {
		t.Fatalf("monitor = %s, %d ms, %v, want the form's GET, 10000 ms, [200]", m.HttpMethod, m.MaxResponseTimeMs, m.AcceptedStatusCodes)
	}
	channels, err := db.New(pool).ListMonitorNotificationChannelIDs(context.Background(), db.ListMonitorNotificationChannelIDsParams{
		MonitorType: "uptime", MonitorID: m.ID,
	})
	if err != nil {
		t.Fatalf("list channels: %v", err)
	}
	if len(channels) != 1 || channels[0] != channel.ID {
		t.Fatalf("channels = %v, want the org's enabled channel %s", channels, channel.ID)
	}
}

func TestMCPCreateCronMonitor_ReturnsPingAndStartURLs(t *testing.T) {
	auth, _, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadWrite)

	got := structured[struct {
		ID              string `json:"id"`
		GracePeriodMins int32  `json:"gracePeriodMins"`
		PingURL         string `json:"pingUrl"`
		StartURL        string `json:"startUrl"`
	}](t, callMCPTool(t, mcp, key, "create_cron_monitor", map[string]any{"name": "Nightly backup", "schedule": "0 3 * * *"}))

	var token string
	if err := pool.QueryRow(context.Background(), `SELECT ping_token FROM cron_monitors WHERE id = $1 AND org_id = $2`, got.ID, user.resp.OrgID).Scan(&token); err != nil {
		t.Fatalf("read the created monitor's token: %v", err)
	}
	if want := "http://localhost:8080/ping/" + token; got.PingURL != want {
		t.Fatalf("pingUrl = %q, want %q", got.PingURL, want)
	}
	if want := "http://localhost:8080/ping/" + token + "/start"; got.StartURL != want {
		t.Fatalf("startUrl = %q, want %q", got.StartURL, want)
	}
	if got.GracePeriodMins != 5 {
		t.Fatalf("gracePeriodMins = %d, want the form's 5", got.GracePeriodMins)
	}
}

func TestMCPCreateSSLAndDomainMonitor_NameDefaultsToTheHostOrDomain(t *testing.T) {
	auth, _, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadWrite)

	ssl := structured[sslMonitorResponse](t, callMCPTool(t, mcp, key, "create_ssl_monitor", map[string]any{"hostname": "https://shop.example.com/cart"}))
	if ssl.Name != "shop.example.com" || ssl.Hostname != "shop.example.com" {
		t.Fatalf("ssl monitor = name %q hostname %q, want shop.example.com", ssl.Name, ssl.Hostname)
	}
	if len(ssl.ExpiryThresholds) != 3 || ssl.ExpiryThresholds[0] != 14 || ssl.ExpiryThresholds[1] != 7 || ssl.ExpiryThresholds[2] != 3 {
		t.Fatalf("ssl thresholds = %v, want the form's 14, 7, 3", ssl.ExpiryThresholds)
	}
	domain := structured[domainMonitorResponse](t, callMCPTool(t, mcp, key, "create_domain_monitor", map[string]any{"domain": "example.com"}))
	if domain.Name != "example.com" || domain.Domain != "example.com" {
		t.Fatalf("domain monitor = name %q domain %q, want example.com", domain.Name, domain.Domain)
	}
	if len(domain.ExpiryThresholds) != 3 || domain.ExpiryThresholds[0] != 30 || domain.ExpiryThresholds[1] != 14 || domain.ExpiryThresholds[2] != 7 {
		t.Fatalf("domain thresholds = %v, want the form's 30, 14, 7", domain.ExpiryThresholds)
	}
}

func TestMCPCreateMonitor_ProjectNameMatchesIgnoringCaseOrIsCreated(t *testing.T) {
	auth, _, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadWrite)
	var acmeID string
	if err := pool.QueryRow(context.Background(), `INSERT INTO projects (org_id, name) VALUES ($1, 'Acme') RETURNING id`, user.resp.OrgID).Scan(&acmeID); err != nil {
		t.Fatalf("insert project: %v", err)
	}

	inAcme := structured[uptimeMonitorResponse](t, callMCPTool(t, mcp, key, "create_uptime_monitor", map[string]any{"url": "https://acme.example.com", "project": "acme"}))
	if inAcme.ProjectID == nil || *inAcme.ProjectID != acmeID {
		t.Fatalf("project = %v, want Acme's %s", inAcme.ProjectID, acmeID)
	}
	if n := countOrgProjects(t, pool, user.resp.OrgID); n != 1 {
		t.Fatalf("%d projects, want Acme alone", n)
	}

	inNew := structured[uptimeMonitorResponse](t, callMCPTool(t, mcp, key, "create_uptime_monitor", map[string]any{"url": "https://globex.example.com", "project": "Globex"}))
	var name string
	if inNew.ProjectID == nil {
		t.Fatal("project = nil, want a new Project Globex")
	}
	if err := pool.QueryRow(context.Background(), `SELECT name FROM projects WHERE id = $1 AND org_id = $2`, *inNew.ProjectID, user.resp.OrgID).Scan(&name); err != nil {
		t.Fatalf("read the new project: %v", err)
	}
	if name != "Globex" {
		t.Fatalf("new project's name = %q, want Globex", name)
	}
}

func TestMCPCreateMonitor_ReadOnlyKeyIsRefusedAndCreatesNothing(t *testing.T) {
	auth, _, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadOnly)

	calls := []struct {
		tool string
		args map[string]any
	}{
		{"create_cron_monitor", map[string]any{"name": "Job", "schedule": "every 1h", "project": "New"}},
		{"create_uptime_monitor", map[string]any{"url": "https://example.com", "project": "New"}},
		{"create_ssl_monitor", map[string]any{"hostname": "example.com", "project": "New"}},
		{"create_domain_monitor", map[string]any{"domain": "example.com", "project": "New"}},
	}
	for _, c := range calls {
		t.Run(c.tool, func(t *testing.T) {
			assertToolError(t, callMCPTool(t, mcp, key, c.tool, c.args), "this API key is read-only")
		})
	}
	if n := countOrgMonitors(t, pool, user.resp.OrgID); n != 0 {
		t.Fatalf("%d monitors created, want none", n)
	}
	if n := countOrgProjects(t, pool, user.resp.OrgID); n != 0 {
		t.Fatalf("%d projects created, want none", n)
	}
}

func TestMCPCreateMonitor_AKeyFromBeforeTheScopeIsReadOnly(t *testing.T) {
	auth, _, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	// Inserted as the release before the scope did: no scope named.
	key := createAPIKeyForOrg(t, pool, uuid.MustParse(user.resp.OrgID))

	assertToolError(t, callMCPTool(t, mcp, key, "create_uptime_monitor", map[string]any{"url": "https://example.com"}), "this API key is read-only")
	if n := countOrgMonitors(t, pool, user.resp.OrgID); n != 0 {
		t.Fatalf("%d monitors created, want none", n)
	}
}

func TestMCPCreateMonitor_AtPlanLimitCreatesNeitherMonitorNorProject(t *testing.T) {
	auth, h, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadWrite)
	for i := 0; i < 10; i++ { // Hobby's limit
		createCronMonitor(t, h, user.access, "Job")
	}

	assertToolError(t, callMCPTool(t, mcp, key, "create_uptime_monitor", map[string]any{"url": "https://example.com", "project": "NewCo"}),
		"monitor limit reached for your plan")
	if n := countOrgMonitors(t, pool, user.resp.OrgID); n != 10 {
		t.Fatalf("%d monitors, want the 10 there were", n)
	}
	if n := countOrgProjects(t, pool, user.resp.OrgID); n != 0 {
		t.Fatalf("%d projects created, want none", n)
	}
}

func TestMCPCreateUptimeMonitor_IntervalBelowPlanMinimumIsRefused(t *testing.T) {
	auth, _, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadWrite)

	// Hobby's minimum is 5 minutes.
	assertToolError(t, callMCPTool(t, mcp, key, "create_uptime_monitor", map[string]any{"url": "https://example.com", "intervalMins": 1}),
		"check interval is below your plan minimum")
	if n := countOrgMonitors(t, pool, user.resp.OrgID); n != 0 {
		t.Fatalf("%d monitors created, want none", n)
	}
}

func TestMCPCreateMonitor_InvalidInputCarriesTheAPIsMessage(t *testing.T) {
	auth, h, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadWrite)

	cases := []struct {
		name string
		tool string
		args map[string]any
		rest http.HandlerFunc
		body map[string]any
	}{
		{
			"an uptime URL that isn't http or https", "create_uptime_monitor",
			map[string]any{"url": "ftp://example.com"},
			h.CreateUptimeMonitor,
			map[string]any{"name": "x", "url": "ftp://example.com", "intervalMins": 10, "maxResponseTimeMs": 10000, "httpMethod": "GET", "acceptedStatusCodes": []int{200}},
		},
		{
			"an invalid cron schedule", "create_cron_monitor",
			map[string]any{"name": "Job", "schedule": "61 * * * *"},
			h.CreateCronMonitor,
			map[string]any{"name": "Job", "schedule": "61 * * * *"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := doAuthed(t, http.MethodPost, tc.rest, user.access, tc.body)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("REST create: want 400, got %d: %s", w.Code, w.Body.String())
			}
			apiMessage := decodeBody[map[string]string](t, w)["error"]

			r := callMCPTool(t, mcp, key, tc.tool, tc.args)
			if !r.IsError || r.text() != apiMessage {
				t.Fatalf("tool result = %q (isError %v), want the API's message %q", r.text(), r.IsError, apiMessage)
			}
		})
	}
	if n := countOrgMonitors(t, pool, user.resp.OrgID); n != 0 {
		t.Fatalf("%d monitors created, want none", n)
	}
}

func TestMCPCreateMonitor_RefusesANewProjectPastTheOrgsCap(t *testing.T) {
	auth, _, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadWrite)
	mustExec(t, pool, `INSERT INTO projects (org_id, name) SELECT $1, 'Project ' || i FROM generate_series(1, 1000) i`, user.resp.OrgID)

	assertToolError(t, callMCPTool(t, mcp, key, "create_uptime_monitor", map[string]any{"url": "https://example.com", "project": "One more"}),
		"too many projects")
	if n := countOrgMonitors(t, pool, user.resp.OrgID); n != 0 {
		t.Fatalf("%d monitors created, want none", n)
	}
}

func TestMCPCreateMonitor_AnEmptyTargetIsReportedNotTheOptionalName(t *testing.T) {
	auth, _, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadWrite)

	// An empty target, not a missing one: the tools' schema already refuses a missing one.
	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"create_uptime_monitor", map[string]any{"url": ""}, "url is required"},
		{"create_ssl_monitor", map[string]any{"hostname": " "}, "hostname is required"},
		{"create_domain_monitor", map[string]any{"domain": ""}, "hostname is required"},
	}
	for _, c := range cases {
		t.Run(c.tool, func(t *testing.T) {
			assertToolError(t, callMCPTool(t, mcp, key, c.tool, c.args), c.want)
		})
	}
	if n := countOrgMonitors(t, pool, user.resp.OrgID); n != 0 {
		t.Fatalf("%d monitors created, want none", n)
	}
}

func TestMCPCreateMonitor_AWhitespaceProjectMeansNoProject(t *testing.T) {
	auth, _, pool := testMonitorHandler(t)
	user := signUpTestUser(t, auth, pool)
	mcp := testMCPHandler(t, pool)
	key := createScopedAPIKey(t, pool, user.resp.OrgID, db.ApiKeyScopeReadWrite)

	r := callMCPTool(t, mcp, key, "create_uptime_monitor", map[string]any{"url": "https://example.com", "project": "   "})
	if r.IsError {
		t.Fatalf("tool error %q, want the monitor created without a Project", r.text())
	}
	if n := countOrgMonitors(t, pool, user.resp.OrgID); n != 1 {
		t.Fatalf("%d monitors created, want 1", n)
	}
	if n := countOrgProjects(t, pool, user.resp.OrgID); n != 0 {
		t.Fatalf("%d projects created, want none", n)
	}
}

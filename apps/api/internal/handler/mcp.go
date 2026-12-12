package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/checkmeup/checkmeup/internal/config"
	"github.com/checkmeup/checkmeup/internal/db"
	apimiddleware "github.com/checkmeup/checkmeup/internal/middleware"
)

// NewMCPHandler serves the MCP server at /api/v1/mcp (PRD mcp-server): tools
// that list, read and create the monitors of the org whose key RequireAPIKey
// resolved, which must sit in front of it.
//
// Stateless with JSON replies: each POST is answered by one JSON body and
// keeps no session, so nothing streams past the server's WriteTimeout and any
// instance can answer any request.
func NewMCPHandler(cfg *config.Config, pool *pgxpool.Pool, version string) http.Handler {
	monitors := NewMonitorHandler(cfg, pool, nil)
	// A server is built per request, for that request's key; the cache keeps
	// each one from reflecting the tools' input and output schemas again.
	schemas := mcp.NewSchemaCache()
	return mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return newMCPServer(monitors, version, schemas, mcpCaller{
			orgID: apimiddleware.OrgIDFromAPIKey(r.Context()),
			scope: apimiddleware.APIKeyScopeFrom(r.Context()),
		})
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

// mcpCaller is who a request's tools act for: the key's org and its scope.
type mcpCaller struct {
	orgID uuid.UUID
	scope db.ApiKeyScope
}

func newMCPServer(h *MonitorHandler, version string, schemas *mcp.SchemaCache, caller mcpCaller) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "checkmeup", Title: "Checkmeup", Version: version}, &mcp.ServerOptions{SchemaCache: schemas})
	t := mcpTools{h: h, caller: caller}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_monitors",
		Description: "List every monitor of the org, of all six types (cron, uptime, ssl, domain, port, dns), with its id, name, type, status and Project.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.listMonitors)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_monitor",
		Description: "Read one monitor's status by its type and id, as the public API's status endpoint returns it.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.getMonitor)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_cron_monitor",
		Description: "Create a cron job monitor (heartbeat): the job pings its ping URL when it runs, and the monitor alerts when a ping is late. Returns the ping URL and the start URL. Needs a read-write API key.",
	}, t.createCronMonitor)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_uptime_monitor",
		Description: "Create an uptime monitor that requests a URL on an interval and alerts when it's down. Needs a read-write API key.",
	}, t.createUptimeMonitor)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_ssl_monitor",
		Description: "Create an SSL certificate monitor that warns before a hostname's certificate expires. Needs a read-write API key.",
	}, t.createSSLMonitor)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_domain_monitor",
		Description: "Create a domain monitor that warns before a domain's registration expires. Needs a read-write API key.",
	}, t.createDomainMonitor)
	return s
}

// errReadOnlyKey refuses a create tool to a read-only key (ADR auth), which
// every key made before the scope is.
var errReadOnlyKey = &requestError{status: http.StatusForbidden, code: "read_only_key",
	message: "this API key is read-only — create a read-write key in Settings → API keys"}

// toolError is what a tool answers for err: a requestError's own message,
// which the app shows too, and a generic one for anything else, logged.
func toolError(ctx context.Context, tool string, err error) error {
	var re *requestError
	if err == nil || errors.As(err, &re) {
		return err
	}
	slog.ErrorContext(ctx, "mcp tool failed", "tool", tool, "error", err)
	return errors.New("an unexpected error occurred")
}

// mcpTools are the tools' handlers, bound to one request's caller.
type mcpTools struct {
	h      *MonitorHandler
	caller mcpCaller
}

type mcpMonitorSummaryOutput struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Status  string  `json:"status" jsonschema:"waiting, up, down, paused, expiring_soon, expired or error"`
	Project *string `json:"project" jsonschema:"the name of the monitor's Project, null when it has none"`
}

type mcpListMonitorsOutput struct {
	Monitors []mcpMonitorSummaryOutput `json:"monitors"`
}

func (t mcpTools) listMonitors(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, mcpListMonitorsOutput, error) {
	rows, err := t.h.queries.ListOrgMonitorSummaries(ctx, t.caller.orgID)
	if err != nil {
		return nil, mcpListMonitorsOutput{}, toolError(ctx, "list_monitors", err)
	}
	out := mcpListMonitorsOutput{Monitors: make([]mcpMonitorSummaryOutput, len(rows))}
	for i, m := range rows {
		out.Monitors[i] = mcpMonitorSummaryOutput{ID: m.ID.String(), Name: m.Name, Type: m.Type, Status: m.Status}
		if m.ProjectName.Valid {
			out.Monitors[i].Project = &m.ProjectName.String
		}
	}
	return nil, out, nil
}

type mcpGetMonitorInput struct {
	Type string `json:"type" jsonschema:"the monitor's type: cron, uptime, ssl, domain, port or dns"`
	ID   string `json:"id" jsonschema:"the monitor's id, as list_monitors returns it"`
}

func (t mcpTools) getMonitor(ctx context.Context, _ *mcp.CallToolRequest, in mcpGetMonitorInput) (*mcp.CallToolResult, monitorStatusResponse, error) {
	id, err := uuid.Parse(in.ID)
	if err != nil {
		return nil, monitorStatusResponse{}, badRequest("invalid monitor id")
	}
	resp, err := t.h.monitorStatus(ctx, t.caller.orgID, in.Type, id)
	return nil, resp, toolError(ctx, "get_monitor", err)
}

// ─── create tools ────────────────────────────────────────────────────────────
// Each takes the fields its type's form in the app asks for; one left out
// takes the form's default. They go through the same create functions as the
// app's requests, so the validation, the plan's limits and the default
// notification channels are the app's.

type mcpCreateCronInput struct {
	Name                string `json:"name" jsonschema:"what the job is, e.g. Nightly backup"`
	Schedule            string `json:"schedule" jsonschema:"when the job runs: a cron expression such as 0 3 * * *, or an interval such as every 1h"`
	GracePeriodMins     int32  `json:"gracePeriodMins,omitempty" jsonschema:"minutes a ping may be late before the monitor is down: 1, 5, 10, 30 or 60; defaults to 5"`
	MaxDurationMins     *int32 `json:"maxDurationMins,omitempty" jsonschema:"alert when a run begun at the start URL lasts longer than this many minutes; off when left out"`
	AlertAfterNFailures int32  `json:"alertAfterNFailures,omitempty" jsonschema:"failures to skip before alerting; defaults to 0, alert at once"`
	Project             string `json:"project,omitempty" jsonschema:"the name of a Project to put the monitor in, matched ignoring case; created when the org has none of that name"`
}

type mcpCronMonitorOutput struct {
	cronMonitorResponse
	StartURL string `json:"startUrl" jsonschema:"the URL the job calls when it starts, to time its runs"`
}

func (t mcpTools) createCronMonitor(ctx context.Context, _ *mcp.CallToolRequest, in mcpCreateCronInput) (*mcp.CallToolResult, mcpCronMonitorOutput, error) {
	if t.caller.scope != db.ApiKeyScopeReadWrite {
		return nil, mcpCronMonitorOutput{}, errReadOnlyKey
	}
	m, err := t.h.createCronMonitor(ctx, t.caller.orgID, createCronMonitorRequest{
		Name:                in.Name,
		Schedule:            in.Schedule,
		GracePeriodMins:     in.GracePeriodMins,
		AlertAfterNFailures: in.AlertAfterNFailures,
		MaxDurationMins:     in.MaxDurationMins,
		ProjectName:         in.Project,
	})
	if err != nil {
		return nil, mcpCronMonitorOutput{}, toolError(ctx, "create_cron_monitor", err)
	}
	resp := t.h.monitorToResponse(m)
	resp.ChannelIDs = t.h.loadNotificationChannelIDs(ctx, "cron", m.ID)
	return nil, mcpCronMonitorOutput{cronMonitorResponse: resp, StartURL: resp.PingURL + "/start"}, nil
}

type mcpCreateUptimeInput struct {
	URL                  string          `json:"url" jsonschema:"the URL to check, starting with http:// or https://"`
	Name                 string          `json:"name,omitempty" jsonschema:"defaults to the URL's host"`
	IntervalMins         *int32          `json:"intervalMins,omitempty" jsonschema:"minutes between checks: 1, 5, 10 or 30; defaults to 10; 1 needs a paid plan"`
	HTTPMethod           string          `json:"httpMethod,omitempty" jsonschema:"GET, HEAD or POST; defaults to GET"`
	AcceptedStatusCodes  []int32         `json:"acceptedStatusCodes,omitempty" jsonschema:"the HTTP status codes that count as up; defaults to [200]"`
	MaxResponseTimeMs    *int32          `json:"maxResponseTimeMs,omitempty" jsonschema:"a slower response is down, 1000 to 30000; defaults to 10000"`
	Keyword              string          `json:"keyword,omitempty" jsonschema:"text the response body must contain, or must not with keywordMode not_contains"`
	KeywordMode          string          `json:"keywordMode,omitempty" jsonschema:"contains or not_contains; defaults to contains"`
	KeywordCaseSensitive bool            `json:"keywordCaseSensitive,omitempty"`
	JSONAssertions       []JsonAssertion `json:"jsonAssertions,omitempty" jsonschema:"checks on a JSON response body; comparator is equals, not_equals, contains, greater_than or less_than"`
	AlertAfterNFailures  int32           `json:"alertAfterNFailures,omitempty" jsonschema:"failures to skip before alerting; defaults to 0, alert at once"`
	Project              string          `json:"project,omitempty" jsonschema:"the name of a Project to put the monitor in, matched ignoring case; created when the org has none of that name"`
}

func (t mcpTools) createUptimeMonitor(ctx context.Context, _ *mcp.CallToolRequest, in mcpCreateUptimeInput) (*mcp.CallToolResult, uptimeMonitorResponse, error) {
	if t.caller.scope != db.ApiKeyScopeReadWrite {
		return nil, uptimeMonitorResponse{}, errReadOnlyKey
	}
	req := createUptimeMonitorRequest{
		Name:                 in.Name,
		URL:                  in.URL,
		IntervalMins:         10,
		AlertAfterNFailures:  in.AlertAfterNFailures,
		Keyword:              in.Keyword,
		KeywordMode:          in.KeywordMode,
		KeywordCaseSensitive: in.KeywordCaseSensitive,
		JsonAssertions:       in.JSONAssertions,
		MaxResponseTimeMs:    10000,
		HttpMethod:           in.HTTPMethod,
		AcceptedStatusCodes:  in.AcceptedStatusCodes,
		ProjectName:          in.Project,
	}
	// The URL is checked before it names the monitor, so an empty one is
	// reported as such rather than as the optional name missing.
	if err := validateURL(in.URL); err != nil {
		return nil, uptimeMonitorResponse{}, toolError(ctx, "create_uptime_monitor", badRequest(err.Error()))
	}
	if strings.TrimSpace(req.Name) == "" {
		req.Name = urlHost(in.URL)
	}
	if in.IntervalMins != nil {
		req.IntervalMins = *in.IntervalMins
	}
	if in.MaxResponseTimeMs != nil {
		req.MaxResponseTimeMs = *in.MaxResponseTimeMs
	}
	if req.HttpMethod == "" {
		req.HttpMethod = string(db.HttpMethodGET)
	}
	if req.AcceptedStatusCodes == nil {
		req.AcceptedStatusCodes = []int32{200}
	}
	m, err := t.h.createUptimeMonitor(ctx, t.caller.orgID, req)
	if err != nil {
		return nil, uptimeMonitorResponse{}, toolError(ctx, "create_uptime_monitor", err)
	}
	resp := t.h.uptimeMonitorToResponse(m)
	resp.ChannelIDs = t.h.loadNotificationChannelIDs(ctx, "uptime", m.ID)
	return nil, resp, nil
}

// urlHost is an uptime monitor's name when none is given: its URL's host, or
// the URL as it is when it has none.
func urlHost(raw string) string {
	raw = strings.TrimSpace(raw)
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return u.Host
	}
	return raw
}

type mcpCreateSSLInput struct {
	Hostname         string  `json:"hostname" jsonschema:"the hostname whose certificate to watch, e.g. example.com"`
	Name             string  `json:"name,omitempty" jsonschema:"defaults to the hostname"`
	ExpiryThresholds []int32 `json:"expiryThresholds,omitempty" jsonschema:"days before expiry to warn at: [30, 14, 7], [14, 7, 3] or [7, 3, 1]; defaults to [14, 7, 3]"`
	Project          string  `json:"project,omitempty" jsonschema:"the name of a Project to put the monitor in, matched ignoring case; created when the org has none of that name"`
}

func (t mcpTools) createSSLMonitor(ctx context.Context, _ *mcp.CallToolRequest, in mcpCreateSSLInput) (*mcp.CallToolResult, sslMonitorResponse, error) {
	if t.caller.scope != db.ApiKeyScopeReadWrite {
		return nil, sslMonitorResponse{}, errReadOnlyKey
	}
	// Checked before it names the monitor, as the uptime tool's URL is.
	host, err := parseHostname(in.Hostname)
	if err != nil {
		return nil, sslMonitorResponse{}, toolError(ctx, "create_ssl_monitor", badRequest(err.Error()))
	}
	name := in.Name
	if strings.TrimSpace(name) == "" {
		name = host
	}
	m, err := t.h.createSSLMonitor(ctx, t.caller.orgID, createSSLMonitorRequest{
		Name: name, Hostname: in.Hostname, ExpiryThresholds: in.ExpiryThresholds, ProjectName: in.Project,
	})
	if err != nil {
		return nil, sslMonitorResponse{}, toolError(ctx, "create_ssl_monitor", err)
	}
	resp := sslMonitorToResponse(m)
	resp.ChannelIDs = t.h.loadNotificationChannelIDs(ctx, "ssl", m.ID)
	return nil, resp, nil
}

type mcpCreateDomainInput struct {
	Domain           string  `json:"domain" jsonschema:"the registered domain to watch, e.g. example.com"`
	Name             string  `json:"name,omitempty" jsonschema:"defaults to the domain"`
	ExpiryThresholds []int32 `json:"expiryThresholds,omitempty" jsonschema:"days before expiry to warn at: [30, 14, 7], [14, 7, 3] or [7, 3, 1]; defaults to [30, 14, 7]"`
	Project          string  `json:"project,omitempty" jsonschema:"the name of a Project to put the monitor in, matched ignoring case; created when the org has none of that name"`
}

func (t mcpTools) createDomainMonitor(ctx context.Context, _ *mcp.CallToolRequest, in mcpCreateDomainInput) (*mcp.CallToolResult, domainMonitorResponse, error) {
	if t.caller.scope != db.ApiKeyScopeReadWrite {
		return nil, domainMonitorResponse{}, errReadOnlyKey
	}
	// Checked before it names the monitor, as the uptime tool's URL is.
	domain, err := parseDomain(in.Domain)
	if err != nil {
		return nil, domainMonitorResponse{}, toolError(ctx, "create_domain_monitor", badRequest(err.Error()))
	}
	name := in.Name
	if strings.TrimSpace(name) == "" {
		name = domain
	}
	m, err := t.h.createDomainMonitor(ctx, t.caller.orgID, createDomainMonitorRequest{
		Name: name, Domain: in.Domain, ExpiryThresholds: in.ExpiryThresholds, ProjectName: in.Project,
	})
	if err != nil {
		return nil, domainMonitorResponse{}, toolError(ctx, "create_domain_monitor", err)
	}
	resp := domainMonitorToResponse(m)
	resp.ChannelIDs = t.h.loadNotificationChannelIDs(ctx, "domain", m.ID)
	return nil, resp, nil
}

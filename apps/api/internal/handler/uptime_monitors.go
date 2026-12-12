package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/respond"
)

// JsonAssertion is one structured assertion evaluated against the response body.
type JsonAssertion struct {
	Path       string `json:"path"`
	Comparator string `json:"comparator"`
	Expected   string `json:"expected"`
}

var validComparators = map[string]bool{
	"equals": true, "not_equals": true, "contains": true,
	"greater_than": true, "less_than": true,
}

func validateJsonAssertions(assertions []JsonAssertion) error {
	for i, a := range assertions {
		if strings.TrimSpace(a.Path) == "" {
			return fmt.Errorf("assertion %d: path is required", i+1)
		}
		if !validComparators[a.Comparator] {
			return fmt.Errorf("assertion %d: invalid comparator %q", i+1, a.Comparator)
		}
	}
	return nil
}

// ─── response types ──────────────────────────────────────────────────────────

type uptimeMonitorResponse struct {
	ID                   string          `json:"id"`
	Name                 string          `json:"name"`
	URL                  string          `json:"url"`
	IntervalMins         int32           `json:"intervalMins"`
	Status               string          `json:"status"`
	AlertsEnabled        bool            `json:"alertsEnabled"`
	MaxAlertsPerIncident int32           `json:"maxAlertsPerIncident"`
	AlertAfterNFailures  int32           `json:"alertAfterNFailures"`
	LastCheckedAt        *string         `json:"lastCheckedAt"`
	CreatedAt            string          `json:"createdAt"`
	ProjectID            *string         `json:"projectId"`
	Uptime24h            *float64        `json:"uptime24h"`
	Keyword              *string         `json:"keyword"`
	KeywordMode          string          `json:"keywordMode"`
	KeywordCaseSensitive bool            `json:"keywordCaseSensitive"`
	JsonAssertions       []JsonAssertion `json:"jsonAssertions"`
	MaxResponseTimeMs    int32           `json:"maxResponseTimeMs"`
	HttpMethod           string          `json:"httpMethod"`
	AcceptedStatusCodes  []int32         `json:"acceptedStatusCodes"`
	ChannelIDs           []string        `json:"channelIds,omitempty"`
}

type uptimeCheckResponse struct {
	ID             string  `json:"id"`
	CheckedAt      string  `json:"checkedAt"`
	StatusCode     *int32  `json:"statusCode"`
	ResponseTimeMs int32   `json:"responseTimeMs"`
	IsUp           bool    `json:"isUp"`
	FailureReason  *string `json:"failureReason"`
}

type uptimeIncidentResponse struct {
	ID         string  `json:"id"`
	StartedAt  string  `json:"startedAt"`
	ResolvedAt *string `json:"resolvedAt"`
}

type uptimeStatsResponse struct {
	Uptime24h *float64 `json:"uptime24h"`
	Uptime7d  *float64 `json:"uptime7d"`
	Uptime30d *float64 `json:"uptime30d"`
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func uptimePct(up, total int64) *float64 {
	if total == 0 {
		return nil
	}
	v := float64(up) / float64(total) * 100.0
	return &v
}

func (h *MonitorHandler) uptimeMonitorToResponse(m db.UptimeMonitor) uptimeMonitorResponse {
	r := uptimeMonitorResponse{
		ID:                   m.ID.String(),
		Name:                 m.Name,
		URL:                  m.Url,
		IntervalMins:         m.IntervalMins,
		Status:               string(m.Status),
		AlertsEnabled:        m.AlertsEnabled,
		MaxAlertsPerIncident: m.MaxAlertsPerIncident,
		AlertAfterNFailures:  m.AlertAfterNFailures,
		CreatedAt:            m.CreatedAt.Time.UTC().Format("2006-01-02T15:04:05Z"),
		ProjectID:            projectIDString(m.ProjectID),
		KeywordMode:          string(m.KeywordMode),
		KeywordCaseSensitive: m.KeywordCaseSensitive,
		JsonAssertions:       []JsonAssertion{},
	}
	if m.LastCheckedAt.Valid {
		t := m.LastCheckedAt.Time.UTC().Format("2006-01-02T15:04:05Z")
		r.LastCheckedAt = &t
	}
	if m.Keyword.Valid {
		r.Keyword = &m.Keyword.String
	}
	if len(m.JsonAssertions) > 0 {
		_ = json.Unmarshal(m.JsonAssertions, &r.JsonAssertions)
	}
	r.MaxResponseTimeMs = m.MaxResponseTimeMs
	r.HttpMethod = string(m.HttpMethod)
	r.AcceptedStatusCodes = m.AcceptedStatusCodes
	return r
}

func uptimeCheckToResponse(c db.UptimeCheck) uptimeCheckResponse {
	r := uptimeCheckResponse{
		ID:             c.ID.String(),
		CheckedAt:      c.CheckedAt.Time.UTC().Format("2006-01-02T15:04:05Z"),
		ResponseTimeMs: c.ResponseTimeMs,
		IsUp:           c.IsUp,
	}
	if c.StatusCode.Valid {
		r.StatusCode = &c.StatusCode.Int32
	}
	if c.FailureReason.Valid {
		r.FailureReason = &c.FailureReason.String
	}
	return r
}

func uptimeIncidentToResponse(i db.UptimeIncident) uptimeIncidentResponse {
	r := uptimeIncidentResponse{
		ID:        i.ID.String(),
		StartedAt: i.StartedAt.Time.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if i.ResolvedAt.Valid {
		t := i.ResolvedAt.Time.UTC().Format("2006-01-02T15:04:05Z")
		r.ResolvedAt = &t
	}
	return r
}

func validateURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return errors.New("url is required")
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("url must start with http:// or https://")
	}
	return nil
}

// validateKeyword allows an empty keyword (PRD keyword-monitoring: clearing it disables the
// check) but enforces the 1-500 char bound from PRD keyword-monitoring when one is set.
func validateKeyword(raw string) error {
	if raw == "" {
		return nil
	}
	if len(raw) > 500 {
		return errors.New("keyword must be 500 characters or fewer")
	}
	return nil
}

// validateUptimeMonitorRequest validates and normalizes the fields shared by
// create and update requests, returning the first validation failure as a
// 400.
func validateUptimeMonitorRequest(name *string, url string, keyword *string, jsonAssertions *[]JsonAssertion, maxResponseTimeMs int32, httpMethod string, acceptedStatusCodes []int32) error {
	*name = strings.TrimSpace(*name)
	if *name == "" {
		return badRequest("name is required")
	}
	if err := validateURL(url); err != nil {
		return badRequest(err.Error())
	}
	*keyword = strings.TrimSpace(*keyword)
	if err := validateKeyword(*keyword); err != nil {
		return badRequest(err.Error())
	}
	if *jsonAssertions == nil {
		*jsonAssertions = []JsonAssertion{}
	}
	if err := validateJsonAssertions(*jsonAssertions); err != nil {
		return badRequest(err.Error())
	}
	if !validHTTPMethods[httpMethod] {
		return badRequest("httpMethod must be one of GET, HEAD, POST")
	}
	if maxResponseTimeMs < 1000 || maxResponseTimeMs > 30000 {
		return badRequest("maxResponseTimeMs must be between 1000 and 30000")
	}
	if len(acceptedStatusCodes) == 0 {
		return badRequest("at least one accepted status code is required")
	}
	for _, code := range acceptedStatusCodes {
		if code < 100 || code > 599 {
			return badRequest("accepted status codes must be between 100 and 599")
		}
	}
	return nil
}

var validHTTPMethods = map[string]bool{
	string(db.HttpMethodGET):  true,
	string(db.HttpMethodHEAD): true,
	string(db.HttpMethodPOST): true,
}

func parseKeywordMode(raw string) db.KeywordMode {
	if raw == string(db.KeywordModeNotContains) {
		return db.KeywordModeNotContains
	}
	return db.KeywordModeContains
}

// encodeJsonAssertions JSON-encodes assertions — shared by create and
// update so neither carries its own copy of the marshal call.
func encodeJsonAssertions(assertions []JsonAssertion) []byte {
	assertionsJSON, _ := json.Marshal(assertions)
	return assertionsJSON
}

// normalizeMaxAlertsPerIncident applies the "negative means default to 3"
// rule shared by create and update.
func normalizeMaxAlertsPerIncident(v int32) int32 {
	if v < 0 {
		return 3
	}
	return v
}

// respondMonitorNotFoundOrInternal writes a 404 if err is pgx.ErrNoRows, a
// 500 for any other non-nil error, and reports whether it wrote a response
// so the caller knows to return immediately. Shared by every handler that
// looks up or mutates a single monitor by ID.
func respondMonitorNotFoundOrInternal(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, pgx.ErrNoRows) {
		respond.Error(w, http.StatusNotFound, "monitor not found", "not_found")
		return true
	}
	respond.Error(w, http.StatusInternalServerError, "internal error", "internal_error")
	return true
}

// ─── handlers ────────────────────────────────────────────────────────────────

// ListUptimeMonitors GET /api/v1/monitors/uptime
func (h *MonitorHandler) ListUptimeMonitors(w http.ResponseWriter, r *http.Request) {
	orgID, err := orgIDFrom(r)
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "authentication required", "unauthenticated")
		return
	}

	monitors, err := h.queries.ListUptimeMonitors(r.Context(), orgID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal error", "internal_error")
		return
	}

	result := make([]uptimeMonitorResponse, len(monitors))
	for i, m := range monitors {
		r2 := h.uptimeMonitorToResponse(m)
		if stats, err := h.queries.GetUptimeStats(r.Context(), m.ID); err == nil {
			r2.Uptime24h = uptimePct(stats.Up24h, stats.Total24h)
		}
		result[i] = r2
	}
	respond.JSON(w, http.StatusOK, result)
}

type createUptimeMonitorRequest struct {
	Name                 string            `json:"name"`
	URL                  string            `json:"url"`
	IntervalMins         int32             `json:"intervalMins"`
	MaxAlertsPerIncident int32             `json:"maxAlertsPerIncident"`
	AlertAfterNFailures  int32             `json:"alertAfterNFailures"`
	Keyword              string            `json:"keyword"`
	KeywordMode          string            `json:"keywordMode"`
	KeywordCaseSensitive bool              `json:"keywordCaseSensitive"`
	JsonAssertions       []JsonAssertion   `json:"jsonAssertions"`
	MaxResponseTimeMs    int32             `json:"maxResponseTimeMs"`
	HttpMethod           string            `json:"httpMethod"`
	AcceptedStatusCodes  []int32           `json:"acceptedStatusCodes"`
	ChannelIDs           []string          `json:"channelIds"`
	ProjectID            optionalProjectID `json:"projectId,omitzero"`
	// ProjectName puts the monitor in the org's Project of that name, found
	// ignoring case or created: the MCP server's create tools name a Project,
	// the app sends projectId.
	ProjectName string `json:"-"`
}

// CreateUptimeMonitor POST /api/v1/monitors/uptime
func (h *MonitorHandler) CreateUptimeMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, err := orgIDFrom(r)
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "authentication required", "unauthenticated")
		return
	}

	var req createUptimeMonitorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body", "bad_request")
		return
	}

	monitor, err := h.createUptimeMonitor(r.Context(), orgID, req)
	if err != nil {
		respondRequestError(w, err)
		return
	}

	h.respondUptimeMonitor(w, r, monitor, http.StatusCreated)
}

// createUptimeMonitor creates an uptime monitor in orgID with the checks
// every way of creating one shares: the request's validation, the plan's
// monitor limit and minimum interval, the project and the default
// notification channels. Its error is a requestError for anything the
// request or the plan refuses.
func (h *MonitorHandler) createUptimeMonitor(ctx context.Context, orgID uuid.UUID, req createUptimeMonitorRequest) (db.UptimeMonitor, error) {
	if err := validateUptimeMonitorRequest(&req.Name, req.URL, &req.Keyword, &req.JsonAssertions, req.MaxResponseTimeMs, req.HttpMethod, req.AcceptedStatusCodes); err != nil {
		return db.UptimeMonitor{}, err
	}
	clampedInterval, err := h.allowNewMonitorEvery(ctx, orgID, "uptime_monitor", req.IntervalMins)
	if err != nil {
		return db.UptimeMonitor{}, err
	}
	req.IntervalMins = clampedInterval
	req.MaxAlertsPerIncident = normalizeMaxAlertsPerIncident(req.MaxAlertsPerIncident)
	projectID, err := h.newMonitorProjectID(ctx, orgID, req.ProjectID, req.ProjectName)
	if err != nil {
		return db.UptimeMonitor{}, err
	}
	monitor, err := h.queries.CreateUptimeMonitor(ctx, db.CreateUptimeMonitorParams{
		ProjectID:            projectID,
		OrgID:                orgID,
		Name:                 req.Name,
		Url:                  strings.TrimSpace(req.URL),
		IntervalMins:         req.IntervalMins,
		MaxAlertsPerIncident: req.MaxAlertsPerIncident,
		AlertAfterNFailures:  req.AlertAfterNFailures,
		Keyword:              pgtype.Text{String: req.Keyword, Valid: req.Keyword != ""},
		KeywordMode:          parseKeywordMode(req.KeywordMode),
		KeywordCaseSensitive: req.KeywordCaseSensitive,
		JsonAssertions:       encodeJsonAssertions(req.JsonAssertions),
		MaxResponseTimeMs:    req.MaxResponseTimeMs,
		HttpMethod:           db.HttpMethod(req.HttpMethod),
		AcceptedStatusCodes:  req.AcceptedStatusCodes,
	})
	if isProjectRefused(err) {
		return db.UptimeMonitor{}, errProjectRefused
	}
	if err != nil {
		return db.UptimeMonitor{}, err
	}
	if err := h.applyMonitorNotificationChannels(ctx, orgID, "uptime", monitor.ID, req.ChannelIDs); err != nil {
		return db.UptimeMonitor{}, err
	}
	return monitor, nil
}

// respondUptimeMonitor writes the standard uptime-monitor response body
// (monitor fields + its notification channel IDs) — shared by
// CreateUptimeMonitor and UpdateUptimeMonitor, which otherwise duplicated
// this exact tail.
func (h *MonitorHandler) respondUptimeMonitor(w http.ResponseWriter, r *http.Request, monitor db.UptimeMonitor, status int) {
	resp := h.uptimeMonitorToResponse(monitor)
	resp.ChannelIDs = h.loadNotificationChannelIDs(r.Context(), "uptime", monitor.ID)
	respond.JSON(w, status, resp)
}

// GetUptimeMonitor GET /api/v1/monitors/uptime/{id}
func (h *MonitorHandler) GetUptimeMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, monitorID, ok := monitorIDs(w, r)
	if !ok {
		return
	}

	monitor, err := h.queries.GetUptimeMonitor(r.Context(), db.GetUptimeMonitorParams{
		ID: monitorID, OrgID: orgID,
	})
	if respondMonitorNotFoundOrInternal(w, err) {
		return
	}

	detail, err := h.loadUptimeMonitorDetail(r.Context(), monitorID, parsePageParam(r))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal error", "internal_error")
		return
	}

	resp := h.uptimeMonitorToResponse(monitor)
	resp.ChannelIDs = h.loadNotificationChannelIDs(r.Context(), "uptime", monitor.ID)

	respond.JSON(w, http.StatusOK, map[string]any{
		"monitor":   resp,
		"chartData": detail.chart,
		"checks":    detail.checks,
		"incidents": detail.incidents,
		"stats": uptimeStatsResponse{
			Uptime24h: uptimePct(detail.stats.Up24h, detail.stats.Total24h),
			Uptime7d:  uptimePct(detail.stats.Up7d, detail.stats.Total7d),
			Uptime30d: uptimePct(detail.stats.Up30d, detail.stats.Total30d),
		},
	})
}

// parsePageParam parses the 1-based "page" query param into a 0-based page
// index, defaulting to 0 for missing/invalid/non-positive values.
func parsePageParam(r *http.Request) int32 {
	p := r.URL.Query().Get("page")
	if p == "" {
		return 0
	}
	n, err := strconv.Atoi(p)
	if err != nil || n <= 0 {
		return 0
	}
	return int32(n - 1)
}

type uptimeMonitorDetail struct {
	chart     []uptimeCheckResponse
	checks    []uptimeCheckResponse
	incidents []uptimeIncidentResponse
	stats     db.GetUptimeStatsRow
}

// loadUptimeMonitorDetail fetches the chart/checks/incidents/stats data shown
// on the uptime monitor detail page and converts it to response types.
func (h *MonitorHandler) loadUptimeMonitorDetail(ctx context.Context, monitorID uuid.UUID, page int32) (uptimeMonitorDetail, error) {
	chartData, err := h.queries.ListUptimeChecks24h(ctx, monitorID)
	if err != nil {
		return uptimeMonitorDetail{}, err
	}

	checks, err := h.queries.ListUptimeChecks(ctx, db.ListUptimeChecksParams{
		MonitorID: monitorID,
		Limit:     50,
		Offset:    page * 50,
	})
	if err != nil {
		return uptimeMonitorDetail{}, err
	}

	incidents, err := h.queries.ListUptimeIncidents(ctx, monitorID)
	if err != nil {
		return uptimeMonitorDetail{}, err
	}

	stats, err := h.queries.GetUptimeStats(ctx, monitorID)
	if err != nil {
		return uptimeMonitorDetail{}, err
	}

	return uptimeMonitorDetail{
		chart:     uptimeChecksToResponse(chartData),
		checks:    uptimeChecksToResponse(checks),
		incidents: uptimeIncidentsToResponse(incidents),
		stats:     stats,
	}, nil
}

func uptimeChecksToResponse(checks []db.UptimeCheck) []uptimeCheckResponse {
	resp := make([]uptimeCheckResponse, len(checks))
	for i, c := range checks {
		resp[i] = uptimeCheckToResponse(c)
	}
	return resp
}

func uptimeIncidentsToResponse(incidents []db.UptimeIncident) []uptimeIncidentResponse {
	resp := make([]uptimeIncidentResponse, len(incidents))
	for i, inc := range incidents {
		resp[i] = uptimeIncidentToResponse(inc)
	}
	return resp
}

type updateUptimeMonitorRequest struct {
	Name                 string            `json:"name"`
	URL                  string            `json:"url"`
	IntervalMins         int32             `json:"intervalMins"`
	AlertsEnabled        bool              `json:"alertsEnabled"`
	MaxAlertsPerIncident int32             `json:"maxAlertsPerIncident"`
	AlertAfterNFailures  int32             `json:"alertAfterNFailures"`
	Keyword              string            `json:"keyword"`
	KeywordMode          string            `json:"keywordMode"`
	KeywordCaseSensitive bool              `json:"keywordCaseSensitive"`
	JsonAssertions       []JsonAssertion   `json:"jsonAssertions"`
	MaxResponseTimeMs    int32             `json:"maxResponseTimeMs"`
	HttpMethod           string            `json:"httpMethod"`
	AcceptedStatusCodes  []int32           `json:"acceptedStatusCodes"`
	ChannelIDs           []string          `json:"channelIds"`
	ProjectID            optionalProjectID `json:"projectId,omitzero"`
}

// UpdateUptimeMonitor PATCH /api/v1/monitors/uptime/{id}
func (h *MonitorHandler) UpdateUptimeMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, monitorID, ok := monitorIDs(w, r)
	if !ok {
		return
	}

	var req updateUptimeMonitorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body", "bad_request")
		return
	}

	if err := validateUptimeMonitorRequest(&req.Name, req.URL, &req.Keyword, &req.JsonAssertions, req.MaxResponseTimeMs, req.HttpMethod, req.AcceptedStatusCodes); err != nil {
		respondRequestError(w, err)
		return
	}

	clampedInterval, err := h.allowInterval(r.Context(), orgID, "uptime_monitor", req.IntervalMins)
	if err != nil {
		respondRequestError(w, err)
		return
	}
	req.IntervalMins = clampedInterval
	req.MaxAlertsPerIncident = normalizeMaxAlertsPerIncident(req.MaxAlertsPerIncident)
	projectID, err := parseProjectID(req.ProjectID)
	if err != nil {
		respondRequestError(w, err)
		return
	}
	monitor, err := h.queries.UpdateUptimeMonitor(r.Context(), db.UpdateUptimeMonitorParams{
		SetProject:           req.ProjectID.Set,
		ProjectID:            projectID,
		ID:                   monitorID,
		OrgID:                orgID,
		Name:                 req.Name,
		Url:                  strings.TrimSpace(req.URL),
		IntervalMins:         req.IntervalMins,
		AlertsEnabled:        req.AlertsEnabled,
		MaxAlertsPerIncident: req.MaxAlertsPerIncident,
		AlertAfterNFailures:  req.AlertAfterNFailures,
		Keyword:              pgtype.Text{String: req.Keyword, Valid: req.Keyword != ""},
		KeywordMode:          parseKeywordMode(req.KeywordMode),
		KeywordCaseSensitive: req.KeywordCaseSensitive,
		JsonAssertions:       encodeJsonAssertions(req.JsonAssertions),
		MaxResponseTimeMs:    req.MaxResponseTimeMs,
		HttpMethod:           db.HttpMethod(req.HttpMethod),
		AcceptedStatusCodes:  req.AcceptedStatusCodes,
	})
	if respondProjectRefused(w, err) {
		return
	}
	if respondMonitorNotFoundOrInternal(w, err) {
		return
	}
	if err := h.setMonitorNotificationChannels(r.Context(), orgID, "uptime", monitorID, req.ChannelIDs); err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal error", "internal_error")
		return
	}

	h.respondUptimeMonitor(w, r, monitor, http.StatusOK)
}

// PauseUptimeMonitor POST /api/v1/monitors/uptime/{id}/pause
func (h *MonitorHandler) PauseUptimeMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, monitorID, ok := monitorIDs(w, r)
	if !ok {
		return
	}

	monitor, err := h.queries.PauseUptimeMonitor(r.Context(), db.PauseUptimeMonitorParams{
		ID: monitorID, OrgID: orgID,
	})
	if respondMonitorNotFoundOrInternal(w, err) {
		return
	}
	respond.JSON(w, http.StatusOK, h.uptimeMonitorToResponse(monitor))
}

// ResumeUptimeMonitor POST /api/v1/monitors/uptime/{id}/resume
func (h *MonitorHandler) ResumeUptimeMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, monitorID, ok := monitorIDs(w, r)
	if !ok {
		return
	}
	if err := h.allowResume(r.Context(), orgID); err != nil {
		respondRequestError(w, err)
		return
	}

	monitor, err := h.queries.ResumeUptimeMonitor(r.Context(), db.ResumeUptimeMonitorParams{
		ID: monitorID, OrgID: orgID,
	})
	if respondMonitorNotFoundOrInternal(w, err) {
		return
	}
	respond.JSON(w, http.StatusOK, h.uptimeMonitorToResponse(monitor))
}

// DeleteUptimeMonitor DELETE /api/v1/monitors/uptime/{id}
func (h *MonitorHandler) DeleteUptimeMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, monitorID, ok := monitorIDs(w, r)
	if !ok {
		return
	}

	if err := h.queries.DeleteUptimeMonitor(r.Context(), db.DeleteUptimeMonitorParams{
		ID: monitorID, OrgID: orgID,
	}); err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal error", "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

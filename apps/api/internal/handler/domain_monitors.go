package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/respond"
	"github.com/checkmeup/checkmeup/internal/whois"
)

// ─── response types ──────────────────────────────────────────────────────────

type domainMonitorResponse struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Domain           string   `json:"domain"`
	Status           string   `json:"status"`
	AlertsEnabled    bool     `json:"alertsEnabled"`
	ExpiryThresholds []int32  `json:"expiryThresholds"`
	ExpiresAt        *string  `json:"expiresAt"`
	Registrar        *string  `json:"registrar"`
	ErrorMsg         *string  `json:"errorMsg"`
	DaysUntilExpiry  *int     `json:"daysUntilExpiry"`
	LastCheckedAt    *string  `json:"lastCheckedAt"`
	CreatedAt        string   `json:"createdAt"`
	ProjectID        *string  `json:"projectId"`
	ChannelIDs       []string `json:"channelIds,omitempty"`
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func domainMonitorToResponse(m db.DomainMonitor) domainMonitorResponse {
	r := domainMonitorResponse{
		ID:               m.ID.String(),
		Name:             m.Name,
		Domain:           m.Domain,
		Status:           string(m.Status),
		AlertsEnabled:    m.AlertsEnabled,
		ExpiryThresholds: m.ExpiryThresholds,
		CreatedAt:        m.CreatedAt.Time.UTC().Format("2006-01-02T15:04:05Z"),
		ProjectID:        projectIDString(m.ProjectID),
	}
	if m.ExpiresAt.Valid {
		t := m.ExpiresAt.Time.UTC().Format("2006-01-02T15:04:05Z")
		r.ExpiresAt = &t
		days := int(time.Until(m.ExpiresAt.Time).Hours() / 24)
		r.DaysUntilExpiry = &days
	}
	if m.Registrar.Valid {
		r.Registrar = &m.Registrar.String
	}
	if m.ErrorMsg.Valid {
		r.ErrorMsg = &m.ErrorMsg.String
	}
	if m.LastCheckedAt.Valid {
		t := m.LastCheckedAt.Time.UTC().Format("2006-01-02T15:04:05Z")
		r.LastCheckedAt = &t
	}
	return r
}

// parseDomain is parseHostname plus a refusal of TLDs whose registries
// publish no expiry date at all (ADR domain-lookups): a monitor for one could
// only ever show an error.
func parseDomain(raw string) (string, error) {
	domain, err := parseHostname(raw)
	if err != nil {
		return "", err
	}
	if msg := whois.Unsupported(domain); msg != "" {
		return "", errors.New(msg)
	}
	return domain, nil
}

// ─── handlers ────────────────────────────────────────────────────────────────

// ListDomainMonitors GET /api/v1/monitors/domain
func (h *MonitorHandler) ListDomainMonitors(w http.ResponseWriter, r *http.Request) {
	orgID, err := orgIDFrom(r)
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "authentication required", "unauthenticated")
		return
	}

	monitors, err := h.queries.ListDomainMonitors(r.Context(), orgID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal error", "internal_error")
		return
	}

	result := make([]domainMonitorResponse, len(monitors))
	for i, m := range monitors {
		result[i] = domainMonitorToResponse(m)
	}
	respond.JSON(w, http.StatusOK, result)
}

type createDomainMonitorRequest struct {
	Name       string            `json:"name"`
	Domain     string            `json:"domain"`
	ChannelIDs []string          `json:"channelIds"`
	ProjectID  optionalProjectID `json:"projectId,omitzero"`
	// Left out: the type's default.
	ExpiryThresholds []int32 `json:"expiryThresholds"`
	// ProjectName puts the monitor in the org's Project of that name, found
	// ignoring case or created: the MCP server's create tools name a Project,
	// the app sends projectId.
	ProjectName string `json:"-"`
}

// CreateDomainMonitor POST /api/v1/monitors/domain
func (h *MonitorHandler) CreateDomainMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, err := orgIDFrom(r)
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "authentication required", "unauthenticated")
		return
	}

	var req createDomainMonitorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body", "bad_request")
		return
	}

	monitor, err := h.createDomainMonitor(r.Context(), orgID, req)
	if err != nil {
		respondRequestError(w, err)
		return
	}

	resp := domainMonitorToResponse(monitor)
	resp.ChannelIDs = h.loadNotificationChannelIDs(r.Context(), "domain", monitor.ID)
	respond.JSON(w, http.StatusCreated, resp)
}

// createDomainMonitor creates a domain monitor in orgID with the checks every
// way of creating one shares: the request's validation, the plan's monitor
// limit, the project and the default notification channels. Its error is a
// requestError for anything the request or the plan refuses.
func (h *MonitorHandler) createDomainMonitor(ctx context.Context, orgID uuid.UUID, req createDomainMonitorRequest) (db.DomainMonitor, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return db.DomainMonitor{}, badRequest("name is required")
	}
	// Apex domain has the same shape requirements as an SSL monitor's
	// hostname (no scheme, no path, no port) — reusing parseHostname avoids
	// duplicating that validation.
	domain, err := parseDomain(req.Domain)
	if err != nil {
		return db.DomainMonitor{}, badRequest(err.Error())
	}

	thresholds, err := parseExpiryThresholds(req.ExpiryThresholds, defaultDomainExpiryThresholds)
	if err != nil {
		return db.DomainMonitor{}, err
	}

	if err := h.allowNewMonitor(ctx, orgID, "domain_monitor"); err != nil {
		return db.DomainMonitor{}, err
	}

	projectID, err := h.newMonitorProjectID(ctx, orgID, req.ProjectID, req.ProjectName)
	if err != nil {
		return db.DomainMonitor{}, err
	}
	monitor, err := h.queries.CreateDomainMonitor(ctx, db.CreateDomainMonitorParams{
		ExpiryThresholds: thresholds,
		ProjectID:        projectID,
		OrgID:            orgID,
		Name:             req.Name,
		Domain:           domain,
	})
	if isProjectRefused(err) {
		return db.DomainMonitor{}, errProjectRefused
	}
	if err != nil {
		return db.DomainMonitor{}, err
	}
	if err := h.applyMonitorNotificationChannels(ctx, orgID, "domain", monitor.ID, req.ChannelIDs); err != nil {
		return db.DomainMonitor{}, err
	}
	return monitor, nil
}

// GetDomainMonitor GET /api/v1/monitors/domain/{id}
func (h *MonitorHandler) GetDomainMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, monitorID, ok := monitorIDs(w, r)
	if !ok {
		return
	}

	monitor, err := h.queries.GetDomainMonitor(r.Context(), db.GetDomainMonitorParams{
		ID: monitorID, OrgID: orgID,
	})
	if respondMonitorNotFoundOrInternal(w, err) {
		return
	}

	resp := domainMonitorToResponse(monitor)
	resp.ChannelIDs = h.loadNotificationChannelIDs(r.Context(), "domain", monitor.ID)
	respond.JSON(w, http.StatusOK, resp)
}

type updateDomainMonitorRequest struct {
	Name          string            `json:"name"`
	Domain        string            `json:"domain"`
	AlertsEnabled bool              `json:"alertsEnabled"`
	ChannelIDs    []string          `json:"channelIds"`
	ProjectID     optionalProjectID `json:"projectId,omitzero"`
	// Left out: unchanged.
	ExpiryThresholds []int32 `json:"expiryThresholds"`
}

// UpdateDomainMonitor PATCH /api/v1/monitors/domain/{id}
func (h *MonitorHandler) UpdateDomainMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, monitorID, ok := monitorIDs(w, r)
	if !ok {
		return
	}

	var req updateDomainMonitorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body", "bad_request")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		respond.Error(w, http.StatusBadRequest, "name is required", "bad_request")
		return
	}
	domain, err := parseDomain(req.Domain)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error(), "bad_request")
		return
	}

	projectID, err := parseProjectID(req.ProjectID)
	if err != nil {
		respondRequestError(w, err)
		return
	}
	thresholds, err := parseExpiryThresholds(req.ExpiryThresholds, nil)
	if err != nil {
		respondRequestError(w, err)
		return
	}
	monitor, err := h.queries.UpdateDomainMonitor(r.Context(), db.UpdateDomainMonitorParams{
		SetProject:    req.ProjectID.Set,
		ProjectID:     projectID,
		ID:            monitorID,
		OrgID:         orgID,
		Name:          req.Name,
		Domain:        domain,
		AlertsEnabled: req.AlertsEnabled,
	})
	if respondProjectRefused(w, err) {
		return
	}
	if respondMonitorNotFoundOrInternal(w, err) {
		return
	}
	if thresholds != nil {
		updated, err := h.queries.SetDomainExpiryThresholds(r.Context(), db.SetDomainExpiryThresholdsParams{
			ExpiryThresholds: thresholds, ID: monitorID, OrgID: orgID,
		})
		switch {
		case err == nil:
			monitor = updated
		case !errors.Is(err, pgx.ErrNoRows): // no row: unchanged
			respond.InternalError(w)
			return
		}
	}
	if err := h.setMonitorNotificationChannels(r.Context(), orgID, "domain", monitorID, req.ChannelIDs); err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal error", "internal_error")
		return
	}

	resp := domainMonitorToResponse(monitor)
	resp.ChannelIDs = h.loadNotificationChannelIDs(r.Context(), "domain", monitorID)
	respond.JSON(w, http.StatusOK, resp)
}

// PauseDomainMonitor POST /api/v1/monitors/domain/{id}/pause
func (h *MonitorHandler) PauseDomainMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, monitorID, ok := monitorIDs(w, r)
	if !ok {
		return
	}

	monitor, err := h.queries.PauseDomainMonitor(r.Context(), db.PauseDomainMonitorParams{
		ID: monitorID, OrgID: orgID,
	})
	if respondMonitorNotFoundOrInternal(w, err) {
		return
	}
	respond.JSON(w, http.StatusOK, domainMonitorToResponse(monitor))
}

// ResumeDomainMonitor POST /api/v1/monitors/domain/{id}/resume
func (h *MonitorHandler) ResumeDomainMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, monitorID, ok := monitorIDs(w, r)
	if !ok {
		return
	}
	if err := h.allowResume(r.Context(), orgID); err != nil {
		respondRequestError(w, err)
		return
	}

	monitor, err := h.queries.ResumeDomainMonitor(r.Context(), db.ResumeDomainMonitorParams{
		ID: monitorID, OrgID: orgID,
	})
	if respondMonitorNotFoundOrInternal(w, err) {
		return
	}
	respond.JSON(w, http.StatusOK, domainMonitorToResponse(monitor))
}

// DeleteDomainMonitor DELETE /api/v1/monitors/domain/{id}
func (h *MonitorHandler) DeleteDomainMonitor(w http.ResponseWriter, r *http.Request) {
	orgID, monitorID, ok := monitorIDs(w, r)
	if !ok {
		return
	}

	if err := h.queries.DeleteDomainMonitor(r.Context(), db.DeleteDomainMonitorParams{
		ID: monitorID, OrgID: orgID,
	}); err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal error", "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

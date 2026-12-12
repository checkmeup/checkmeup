package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/checkmeup/checkmeup/internal/db"
	apimiddleware "github.com/checkmeup/checkmeup/internal/middleware"
	"github.com/checkmeup/checkmeup/internal/respond"
)

// monitorStatusResponse is the public API's read-only status projection —
// intentionally narrower than the session-authenticated detail responses in
// monitors.go/ssl_monitors.go/etc: this is an external contract (ADR auth)
// versioned like any other public endpoint (ADR api), so it only carries
// what a third-party integration (CI dashboard, status LED) actually needs.
type monitorStatusResponse struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Type             string            `json:"type"`
	Status           string            `json:"status"`
	LastCheckedAt    *string           `json:"lastCheckedAt"`
	ExpiresAt        *string           `json:"expiresAt,omitempty"`
	DaysUntilExpiry  *int              `json:"daysUntilExpiry,omitempty"`
	LastPingMetadata map[string]string `json:"lastPingMetadata,omitempty"`
}

func publicMonitorIDs(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	orgID := apimiddleware.OrgIDFromAPIKey(r.Context())
	monitorID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid monitor id", "bad_request")
		return uuid.UUID{}, uuid.UUID{}, false
	}
	return orgID, monitorID, true
}

// errMonitorNotFound answers a monitor id that isn't one of the org's.
var errMonitorNotFound = &requestError{status: http.StatusNotFound, code: "not_found", message: "monitor not found"}

// monitorStatusReaders read one monitor of each type as its public status,
// pgx.ErrNoRows when the org has no such monitor.
var monitorStatusReaders = map[string]func(h *MonitorHandler, ctx context.Context, orgID, id uuid.UUID) (monitorStatusResponse, error){
	"cron":   (*MonitorHandler).cronStatus,
	"uptime": (*MonitorHandler).uptimeStatus,
	"ssl":    (*MonitorHandler).sslStatus,
	"domain": (*MonitorHandler).domainStatus,
	"port":   (*MonitorHandler).portStatus,
	"dns":    (*MonitorHandler).dnsStatus,
}

// monitorStatus reads the public status of orgID's monitor of type
// monitorType: a 400 for an unknown type, errMonitorNotFound when the org has
// no such monitor. The public API's status endpoints and the MCP server's
// get_monitor tool both answer with it.
func (h *MonitorHandler) monitorStatus(ctx context.Context, orgID uuid.UUID, monitorType string, id uuid.UUID) (monitorStatusResponse, error) {
	read, ok := monitorStatusReaders[monitorType]
	if !ok {
		return monitorStatusResponse{}, badRequest("invalid monitor type: " + monitorType)
	}
	resp, err := read(h, ctx, orgID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return monitorStatusResponse{}, errMonitorNotFound
	}
	return resp, err
}

// serveMonitorStatus answers GET /api/v1/public/monitors/{type}/{id}/status.
func (h *MonitorHandler) serveMonitorStatus(w http.ResponseWriter, r *http.Request, monitorType string) {
	orgID, monitorID, ok := publicMonitorIDs(w, r)
	if !ok {
		return
	}
	resp, err := h.monitorStatus(r.Context(), orgID, monitorType, monitorID)
	if err != nil {
		respondRequestError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, resp)
}

// GetCronStatus handles GET /api/v1/public/monitors/cron/{id}/status.
func (h *MonitorHandler) GetCronStatus(w http.ResponseWriter, r *http.Request) {
	h.serveMonitorStatus(w, r, "cron")
}

// GetUptimeStatus handles GET /api/v1/public/monitors/uptime/{id}/status.
func (h *MonitorHandler) GetUptimeStatus(w http.ResponseWriter, r *http.Request) {
	h.serveMonitorStatus(w, r, "uptime")
}

// GetPortStatus handles GET /api/v1/public/monitors/port/{id}/status.
func (h *MonitorHandler) GetPortStatus(w http.ResponseWriter, r *http.Request) {
	h.serveMonitorStatus(w, r, "port")
}

// GetDNSStatus handles GET /api/v1/public/monitors/dns/{id}/status.
func (h *MonitorHandler) GetDNSStatus(w http.ResponseWriter, r *http.Request) {
	h.serveMonitorStatus(w, r, "dns")
}

// GetSSLStatus handles GET /api/v1/public/monitors/ssl/{id}/status.
func (h *MonitorHandler) GetSSLStatus(w http.ResponseWriter, r *http.Request) {
	h.serveMonitorStatus(w, r, "ssl")
}

// GetDomainStatus handles GET /api/v1/public/monitors/domain/{id}/status.
func (h *MonitorHandler) GetDomainStatus(w http.ResponseWriter, r *http.Request) {
	h.serveMonitorStatus(w, r, "domain")
}

func formatTimestamp(t pgtype.Timestamptz) *string {
	if !t.Valid {
		return nil
	}
	s := t.Time.UTC().Format("2006-01-02T15:04:05Z")
	return &s
}

// withExpiry adds an SSL or domain monitor's expiry to its status.
func withExpiry(resp monitorStatusResponse, expiresAt pgtype.Timestamptz) monitorStatusResponse {
	if expiresAt.Valid {
		resp.ExpiresAt = formatTimestamp(expiresAt)
		days := int(time.Until(expiresAt.Time).Hours() / 24)
		resp.DaysUntilExpiry = &days
	}
	return resp
}

func (h *MonitorHandler) cronStatus(ctx context.Context, orgID, id uuid.UUID) (monitorStatusResponse, error) {
	m, err := h.queries.GetCronMonitor(ctx, db.GetCronMonitorParams{ID: id, OrgID: orgID})
	if err != nil {
		return monitorStatusResponse{}, err
	}
	resp := monitorStatusResponse{
		ID: m.ID.String(), Name: m.Name, Type: "cron", Status: string(m.Status),
		LastCheckedAt: formatTimestamp(m.LastPingAt),
	}
	if ping, err := h.queries.GetLatestCronPing(ctx, id); err == nil && len(ping.Metadata) > 0 {
		meta := map[string]string{}
		if json.Unmarshal(ping.Metadata, &meta) == nil {
			resp.LastPingMetadata = meta
		}
	}
	return resp, nil
}

func (h *MonitorHandler) uptimeStatus(ctx context.Context, orgID, id uuid.UUID) (monitorStatusResponse, error) {
	m, err := h.queries.GetUptimeMonitor(ctx, db.GetUptimeMonitorParams{ID: id, OrgID: orgID})
	if err != nil {
		return monitorStatusResponse{}, err
	}
	return monitorStatusResponse{
		ID: m.ID.String(), Name: m.Name, Type: "uptime", Status: string(m.Status),
		LastCheckedAt: formatTimestamp(m.LastCheckedAt),
	}, nil
}

func (h *MonitorHandler) portStatus(ctx context.Context, orgID, id uuid.UUID) (monitorStatusResponse, error) {
	m, err := h.queries.GetPortMonitor(ctx, db.GetPortMonitorParams{ID: id, OrgID: orgID})
	if err != nil {
		return monitorStatusResponse{}, err
	}
	return monitorStatusResponse{
		ID: m.ID.String(), Name: m.Name, Type: "port", Status: string(m.Status),
		LastCheckedAt: formatTimestamp(m.LastCheckedAt),
	}, nil
}

func (h *MonitorHandler) dnsStatus(ctx context.Context, orgID, id uuid.UUID) (monitorStatusResponse, error) {
	m, err := h.queries.GetDNSMonitor(ctx, db.GetDNSMonitorParams{ID: id, OrgID: orgID})
	if err != nil {
		return monitorStatusResponse{}, err
	}
	return monitorStatusResponse{
		ID: m.ID.String(), Name: m.Name, Type: "dns", Status: string(m.Status),
		LastCheckedAt: formatTimestamp(m.LastCheckedAt),
	}, nil
}

func (h *MonitorHandler) sslStatus(ctx context.Context, orgID, id uuid.UUID) (monitorStatusResponse, error) {
	m, err := h.queries.GetSSLMonitor(ctx, db.GetSSLMonitorParams{ID: id, OrgID: orgID})
	if err != nil {
		return monitorStatusResponse{}, err
	}
	return withExpiry(monitorStatusResponse{
		ID: m.ID.String(), Name: m.Name, Type: "ssl", Status: string(m.Status),
		LastCheckedAt: formatTimestamp(m.LastCheckedAt),
	}, m.ExpiresAt), nil
}

func (h *MonitorHandler) domainStatus(ctx context.Context, orgID, id uuid.UUID) (monitorStatusResponse, error) {
	m, err := h.queries.GetDomainMonitor(ctx, db.GetDomainMonitorParams{ID: id, OrgID: orgID})
	if err != nil {
		return monitorStatusResponse{}, err
	}
	return withExpiry(monitorStatusResponse{
		ID: m.ID.String(), Name: m.Name, Type: "domain", Status: string(m.Status),
		LastCheckedAt: formatTimestamp(m.LastCheckedAt),
	}, m.ExpiresAt), nil
}

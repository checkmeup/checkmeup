package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/checkmeup/checkmeup/internal/billing"
	"github.com/checkmeup/checkmeup/internal/db"
)

// The plan's limits on monitors (ADR billing), checked at the three moments a
// monitor can grow what an org runs: creating one, changing how often it's
// checked, and resuming a paused one. Each check returns nil, a database
// error, or a 402 plan_limit_reached requestError. kind names the monitor
// type in the "plan limit hit" log, as "dns_monitor".

// allowNewMonitor reports whether orgID may create another monitor. Monitors
// are counted across every type, paused ones included.
func (h *MonitorHandler) allowNewMonitor(ctx context.Context, orgID uuid.UUID, kind string) error {
	_, err := h.planForNewMonitor(ctx, orgID, kind)
	return err
}

// allowNewMonitorEvery is allowNewMonitor for a monitor checked every
// intervalMins, which must also be no less than the plan's minimum; it
// returns the interval to store.
func (h *MonitorHandler) allowNewMonitorEvery(ctx context.Context, orgID uuid.UUID, kind string, intervalMins int32) (int32, error) {
	plan, err := h.planForNewMonitor(ctx, orgID, kind)
	if err != nil {
		return 0, err
	}
	return allowIntervalOnPlan(ctx, orgID, plan, kind, intervalMins)
}

// allowInterval reports whether orgID's plan allows checking a monitor every
// intervalMins, and returns the interval to store. A request below the plan's
// minimum is refused rather than raised to it, so the user sees why.
func (h *MonitorHandler) allowInterval(ctx context.Context, orgID uuid.UUID, kind string, intervalMins int32) (int32, error) {
	plan, err := h.queries.GetOrgPlan(ctx, orgID)
	if err != nil {
		return 0, err
	}
	return allowIntervalOnPlan(ctx, orgID, plan, kind, intervalMins)
}

// allowResume reports whether orgID may resume a paused monitor. Resuming
// creates nothing, but it grows what runs, so after a downgrade it is refused
// once the org's active monitors, paused ones left out, are at the limit.
func (h *MonitorHandler) allowResume(ctx context.Context, orgID uuid.UUID) error {
	plan, err := h.queries.GetOrgPlan(ctx, orgID)
	if err != nil {
		return err
	}
	active, err := h.queries.CountActiveMonitorsForOrg(ctx, orgID)
	if err != nil {
		return err
	}
	if err := billing.CheckMonitorLimit(plan, int(active)); err != nil {
		return refusePlanLimit(ctx, orgID, plan, "monitor_resume", err)
	}
	return nil
}

func (h *MonitorHandler) planForNewMonitor(ctx context.Context, orgID uuid.UUID, kind string) (db.Plan, error) {
	plan, err := h.queries.GetOrgPlan(ctx, orgID)
	if err != nil {
		return "", err
	}
	total, err := h.queries.CountOrgMonitors(ctx, orgID)
	if err != nil {
		return "", err
	}
	if err := billing.CheckMonitorLimit(plan, int(total)); err != nil {
		return "", refusePlanLimit(ctx, orgID, plan, kind, err)
	}
	return plan, nil
}

func allowIntervalOnPlan(ctx context.Context, orgID uuid.UUID, plan db.Plan, kind string, intervalMins int32) (int32, error) {
	clamped, err := billing.ClampInterval(plan, int(intervalMins))
	if err != nil {
		return 0, refusePlanLimit(ctx, orgID, plan, kind+"_interval", err)
	}
	return int32(clamped), nil
}

func refusePlanLimit(ctx context.Context, orgID uuid.UUID, plan db.Plan, resource string, err error) error {
	slog.InfoContext(ctx, "plan limit hit", "org_id", orgID, "plan", plan, "resource", resource)
	return &requestError{status: http.StatusPaymentRequired, code: "plan_limit_reached", message: err.Error()}
}

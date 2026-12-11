-- name: CreateSSLMonitor :one
INSERT INTO ssl_monitors (org_id, name, hostname, project_id, expiry_thresholds)
VALUES ($1, $2, $3, sqlc.narg('project_id'), sqlc.arg(expiry_thresholds)::int[])
RETURNING *;

-- name: GetSSLMonitor :one
SELECT * FROM ssl_monitors WHERE id = $1 AND org_id = $2;

-- name: ListSSLMonitors :many
SELECT * FROM ssl_monitors WHERE org_id = $1 ORDER BY created_at DESC;

-- name: UpdateSSLMonitor :one
UPDATE ssl_monitors
SET name = $3, hostname = $4, alerts_enabled = $5, alert_after_n_failures = $6, max_alerts_per_incident = $7,
    project_id = CASE WHEN sqlc.arg('set_project')::bool THEN sqlc.narg('project_id')::uuid ELSE project_id END,
    updated_at = NOW()
WHERE id = $1 AND org_id = $2
RETURNING *;

-- name: PauseSSLMonitor :one
UPDATE ssl_monitors SET status = 'paused', updated_at = NOW()
WHERE id = $1 AND org_id = $2
RETURNING *;

-- name: ResumeSSLMonitor :one
UPDATE ssl_monitors SET status = 'waiting', next_check_at = NOW(), updated_at = NOW()
WHERE id = $1 AND org_id = $2
RETURNING *;

-- name: DeleteSSLMonitor :exec
DELETE FROM ssl_monitors WHERE id = $1 AND org_id = $2;

-- name: ListDueSSLMonitors :many
SELECT * FROM ssl_monitors
WHERE next_check_at <= NOW() AND status != 'paused'
  AND NOT EXISTS (
    SELECT 1 FROM maintenance_window_monitors mwm
    JOIN maintenance_windows mw ON mw.id = mwm.window_id
    WHERE mwm.monitor_type = 'ssl' AND mwm.monitor_id = ssl_monitors.id
      AND mw.starts_at <= NOW() AND (mw.ends_at IS NULL OR mw.ends_at > NOW())
  );

-- name: ScheduleSSLRecheck :exec
-- A check that errors right after a working one is checked again on the
-- next tick, about 30 seconds later, before the monitor shows Error (ADR alerting).
UPDATE ssl_monitors
SET recheck_pending = true,
    last_checked_at = NOW(),
    next_check_at   = NOW() + INTERVAL '30 seconds',
    updated_at      = NOW()
WHERE id = $1 AND status <> 'paused';

-- name: UpdateSSLMonitorCheck :one
-- The next check is due the next UTC day at the time of day the monitor was
-- created, not 24 hours after this one: that drifts later each day by the
-- tick's wait and the check's own time, and now and then skips a day (PRD
-- expiry-history).
-- An alert this check raised is kept, attempted now, until it is delivered
-- (ClearSSLPendingAlert) or the monitor is fine again; ClaimSSLAlertRetries
-- sends it again meanwhile (PRD alert-delivery). A newer alert replaces it. A check that finishes after a pause writes
-- nothing (no row).
UPDATE ssl_monitors
SET status               = sqlc.arg(status),
    expires_at           = sqlc.arg(expires_at),
    issuer               = sqlc.arg(issuer),
    error_msg            = sqlc.arg(error_msg),
    alerted_30d          = sqlc.arg(alerted_30d),
    alerted_14d          = sqlc.arg(alerted_14d),
    alerted_7d           = sqlc.arg(alerted_7d),
    consecutive_failures = sqlc.arg(consecutive_failures),
    alert_count          = sqlc.arg(alert_count),
    alert                = CASE WHEN sqlc.narg(alert)::jsonb IS NOT NULL THEN sqlc.narg(alert)::jsonb
                                WHEN sqlc.arg(clear_alert)::boolean THEN NULL ELSE alert END,
    alert_attempted_at   = CASE WHEN sqlc.narg(alert)::jsonb IS NOT NULL THEN NOW() ELSE alert_attempted_at END,
    alert_attempts       = CASE WHEN sqlc.narg(alert)::jsonb IS NOT NULL THEN 1 ELSE alert_attempts END,
    recheck_pending      = false,
    last_checked_at      = NOW(),
    next_check_at        = date_trunc('day', NOW(), 'UTC') + INTERVAL '1 day'
                           + (created_at - date_trunc('day', created_at, 'UTC')),
    updated_at           = NOW()
WHERE id = sqlc.arg(id) AND status <> 'paused'
RETURNING *;


-- name: ClearSSLPendingAlert :exec
-- The monitor's pending alert was delivered. A newer one set meanwhile would
-- be cleared with it, but a newer one comes only with the next daily check.
UPDATE ssl_monitors SET alert = NULL WHERE id = $1;

-- name: RestoreSSLPendingAlert :execrows
-- Puts a delivered alert back on the monitor for ClaimSSLAlertRetries: its
-- only delivery was an SMS that failed at the carrier, and so did the Fallback
-- email (PRD alert-delivery). Only while the monitor has no pending alert and
-- no attempt was made after that SMS, so a newer check's alert wins, and while
-- it isn't fine again, as a check that finds it fine clears its alert.
UPDATE ssl_monitors SET alert = sqlc.arg(alert)::jsonb
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id) AND alert IS NULL
  AND alert_attempted_at <= sqlc.arg(sms_created_at)::timestamptz AND status <> 'up';

-- name: ClaimSSLAlertRetries :many
-- Takes the monitors whose pending alert wasn't attempted in the last 5
-- minutes, still with the problem, unmuted and under no maintenance window,
-- and counts the attempt (PRD alert-delivery). One UPDATE, so of two
-- processes running side by side during a deploy only one takes a monitor.
UPDATE ssl_monitors m
SET alert_attempted_at = NOW(), alert_attempts = m.alert_attempts + 1
WHERE m.alert IS NOT NULL
  AND (m.alert_attempted_at IS NULL OR m.alert_attempted_at <= NOW() - INTERVAL '5 minutes')
  AND m.status NOT IN ('up', 'paused', 'waiting') AND m.alerts_enabled
  AND NOT EXISTS (
    SELECT 1 FROM maintenance_window_monitors mwm
    JOIN maintenance_windows mw ON mw.id = mwm.window_id
    WHERE mwm.monitor_type = 'ssl' AND mwm.monitor_id = m.id
      AND mw.starts_at <= NOW() AND (mw.ends_at IS NULL OR mw.ends_at > NOW())
  )
RETURNING m.id, m.id AS monitor_id, m.org_id, m.alert, m.alert_attempts;

-- name: DeleteOldSSLStatusChanges :exec
-- Keeps each monitor's last change before the 90 days: it still holds on
-- their first days (PRD expiry-history).
DELETE FROM ssl_status_changes c
WHERE c.changed_at < NOW() - INTERVAL '90 days'
  AND EXISTS (
    SELECT 1 FROM ssl_status_changes n
    WHERE n.monitor_id = c.monitor_id AND n.changed_at > c.changed_at
      AND n.changed_at < NOW() - INTERVAL '90 days'
  );

-- name: ListSSLStatusChanges :many
-- The monitors' status changes from `since` on, each with its last change
-- before then, which still holds at `since` (PRD expiry-history), oldest
-- first. The ids come from an org-scoped list or a status page's own monitors.
SELECT c.monitor_id, c.changed_at, c.status::text AS status
FROM ssl_status_changes c
WHERE c.monitor_id = ANY(sqlc.arg(monitor_ids)::uuid[])
  AND c.changed_at >= COALESCE(
    (SELECT MAX(p.changed_at) FROM ssl_status_changes p
     WHERE p.monitor_id = c.monitor_id AND p.changed_at < sqlc.arg(since)::timestamptz),
    sqlc.arg(since)::timestamptz)
ORDER BY c.monitor_id, c.changed_at;

-- name: SetSSLExpiryThresholds :one
-- New thresholds clear the warnings of this expiry cycle and set the status
-- from the last known expiry at once; the next daily check warns for the
-- lowest threshold already crossed (PRD expiry-thresholds). A check counts
-- whole days left, so N or fewer days left is less than N+1 days. No row
-- when the thresholds are unchanged.
UPDATE ssl_monitors
SET expiry_thresholds = sqlc.arg(expiry_thresholds)::int[],
    alerted_30d = false, alerted_14d = false, alerted_7d = false, alert_count = 0,
    status = CASE
        WHEN status IN ('up', 'expiring_soon') AND expires_at IS NOT NULL THEN
            CASE WHEN expires_at - NOW() < make_interval(days => (sqlc.arg(expiry_thresholds)::int[])[1] + 1)
                 THEN 'expiring_soon'::ssl_monitor_status ELSE 'up'::ssl_monitor_status END
        ELSE status END,
    updated_at = NOW()
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id)
  AND expiry_thresholds IS DISTINCT FROM sqlc.arg(expiry_thresholds)::int[]
RETURNING *;

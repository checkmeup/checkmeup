-- name: CreateDNSMonitor :one
INSERT INTO dns_monitors (org_id, name, hostname, record_type, expected_value, interval_mins, max_alerts_per_incident, alert_after_n_failures, project_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, sqlc.narg('project_id'))
RETURNING *;

-- name: GetDNSMonitor :one
SELECT * FROM dns_monitors WHERE id = $1 AND org_id = $2;

-- name: ListDNSMonitors :many
SELECT * FROM dns_monitors WHERE org_id = $1 ORDER BY created_at DESC;

-- name: UpdateDNSMonitor :one
-- baseline_captured is unconditionally reset to false: an explicit edit
-- either pins a user-typed value (not a baseline) or clears it back to
-- NULL (baseline not yet re-captured) — either way the prior "auto-captured"
-- flag no longer applies. The next successful check re-captures it if the
-- value is NULL (RecordDNSCheckUp's COALESCE), same as at creation.
-- next_check_at: see UpdateUptimeMonitor.
UPDATE dns_monitors
SET name = $3, hostname = $4, record_type = $5, expected_value = $6, baseline_captured = FALSE,
    interval_mins = $7, alerts_enabled = $8, max_alerts_per_incident = $9, alert_after_n_failures = $10,
    next_check_at = LEAST(next_check_at, last_checked_at + make_interval(mins => $7)),
    project_id = CASE WHEN sqlc.arg('set_project')::bool THEN sqlc.narg('project_id')::uuid ELSE project_id END,
    updated_at = NOW()
WHERE id = $1 AND org_id = $2
RETURNING *;

-- name: PauseDNSMonitor :one
-- Also resolves the monitor's open incident: pausing overwrites a down status,
-- so nothing would see the monitor as down again to resolve it. No recovery
-- alert goes out, since the monitor wasn't seen to recover.
WITH resolved AS (
    UPDATE dns_incidents SET resolved_at = NOW()
    WHERE resolved_at IS NULL AND monitor_id = (
        SELECT m.id FROM dns_monitors m WHERE m.id = sqlc.arg(id) AND m.org_id = sqlc.arg(org_id)
    )
)
UPDATE dns_monitors SET status = 'paused', updated_at = NOW()
WHERE dns_monitors.id = sqlc.arg(id) AND dns_monitors.org_id = sqlc.arg(org_id)
RETURNING *;

-- name: ResumeDNSMonitor :one
UPDATE dns_monitors SET status = 'waiting', next_check_at = NOW(), updated_at = NOW()
WHERE id = $1 AND org_id = $2
RETURNING *;

-- name: DeleteDNSMonitor :exec
DELETE FROM dns_monitors WHERE id = $1 AND org_id = $2;

-- name: ListDueDNSMonitors :many
SELECT * FROM dns_monitors
WHERE next_check_at <= NOW() AND status != 'paused'
  AND NOT EXISTS (
    SELECT 1 FROM maintenance_window_monitors mwm
    JOIN maintenance_windows mw ON mw.id = mwm.window_id
    WHERE mwm.monitor_type = 'dns' AND mwm.monitor_id = dns_monitors.id
      AND mw.starts_at <= NOW() AND (mw.ends_at IS NULL OR mw.ends_at > NOW())
  );

-- name: RecordDNSCheckUp :one
-- next_check_at: see RecordUptimeCheckUp.
-- expected_value/baseline_captured only change the first time (COALESCE is
-- a no-op once expected_value is already set) — this is where a baseline
-- monitor's first successful lookup gets pinned as its comparison value.
-- Marks the monitor up and resolves its open incidents in one statement, so
-- neither happens without the other (PRD alert-delivery): up with an open
-- incident would never resolve it. Returns when the earliest resolved one
-- started, NULL when none was open. A check that finishes after a pause
-- writes nothing (PRD alert-delivery).
WITH up AS (
    UPDATE dns_monitors
    SET status = 'up',
        consecutive_failures = 0,
        last_checked_at = NOW(),
        next_check_at = CASE WHEN next_check_at + interval_mins * INTERVAL '1 minute' > NOW()
                         THEN next_check_at ELSE NOW() END + interval_mins * INTERVAL '1 minute',
        last_resolved_value = $2,
        expected_value = COALESCE(expected_value, $2),
        baseline_captured = (expected_value IS NULL),
        updated_at = NOW()
    WHERE dns_monitors.id = $1 AND dns_monitors.status <> 'paused'
    RETURNING dns_monitors.id
), resolved AS (
    UPDATE dns_incidents SET resolved_at = NOW()
    WHERE resolved_at IS NULL AND monitor_id IN (SELECT id FROM up)
    RETURNING started_at
)
SELECT (SELECT MIN(started_at) FROM resolved)::timestamptz AS incident_started_at;

-- name: RecordDNSCheckFailure :one
UPDATE dns_monitors
SET consecutive_failures = consecutive_failures + 1,
    last_checked_at = NOW(),
    next_check_at = CASE WHEN next_check_at + interval_mins * INTERVAL '1 minute' > NOW()
                         THEN next_check_at ELSE NOW() END + interval_mins * INTERVAL '1 minute',
    last_resolved_value = $2,
    updated_at = NOW()
WHERE id = $1 AND status <> 'paused'
RETURNING *;

-- name: ScheduleDNSRecheck :exec
-- A first failed check is checked again on the next tick, about 30 seconds later,
-- before it counts as a failure (ADR alerting).
UPDATE dns_monitors
SET last_checked_at = NOW(),
    next_check_at = NOW() + INTERVAL '30 seconds',
    updated_at = NOW()
WHERE id = $1 AND status <> 'paused';

-- name: LatestDNSCheckFailed :one
SELECT COALESCE(
  (SELECT NOT is_up FROM dns_checks WHERE monitor_id = $1 ORDER BY checked_at DESC LIMIT 1),
  false
)::boolean AS failed;

-- name: CreateDNSCheck :one
INSERT INTO dns_checks (monitor_id, response_time_ms, is_up, resolved_value, failure_reason)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListDNSChecks :many
SELECT * FROM dns_checks WHERE monitor_id = $1 ORDER BY checked_at DESC LIMIT $2 OFFSET $3;

-- name: ListDNSChecks24h :many
SELECT * FROM dns_checks
WHERE monitor_id = $1 AND checked_at >= NOW() - INTERVAL '24 hours'
ORDER BY checked_at ASC;

-- name: GetDNSStats :one
SELECT
    COUNT(*) FILTER (WHERE is_up AND checked_at >= NOW() - INTERVAL '24 hours')  AS up_24h,
    COUNT(*) FILTER (WHERE checked_at >= NOW() - INTERVAL '24 hours')             AS total_24h,
    COUNT(*) FILTER (WHERE is_up AND checked_at >= NOW() - INTERVAL '7 days')    AS up_7d,
    COUNT(*) FILTER (WHERE checked_at >= NOW() - INTERVAL '7 days')               AS total_7d,
    COUNT(*) FILTER (WHERE is_up AND checked_at >= NOW() - INTERVAL '30 days')   AS up_30d,
    COUNT(*) FILTER (WHERE checked_at >= NOW() - INTERVAL '30 days')              AS total_30d
FROM dns_checks
WHERE monitor_id = $1;

-- name: OpenDNSIncident :one
-- Marks the monitor down and opens its incident in one statement, so neither
-- happens without the other: down with no incident skips every later check.
-- Only from up or waiting: a monitor already down has its incident, and a
-- second check of it, as from a second process during a deploy, opens none
-- (no row). The incident keeps its down alert, attempted now when alerts are
-- on, for ClaimDNSAlertRetries (PRD alert-delivery).
WITH down AS (
    UPDATE dns_monitors SET status = 'down', updated_at = NOW()
    WHERE dns_monitors.id = sqlc.arg(monitor_id) AND dns_monitors.status IN ('up', 'waiting') RETURNING id, alerts_enabled
)
INSERT INTO dns_incidents (monitor_id, alert, alert_attempted_at, alert_attempts)
SELECT down.id, sqlc.arg(alert)::jsonb,
       CASE WHEN down.alerts_enabled THEN NOW() END,
       CASE WHEN down.alerts_enabled THEN 1 ELSE 0 END
FROM down
RETURNING *;

-- name: ClaimDNSAlertRetries :many
-- Takes the open incidents whose down alert never went out and wasn't
-- attempted in the last 5 minutes, on a monitor still down, unmuted and
-- under no maintenance window, and counts the attempt (PRD alert-delivery).
-- One UPDATE, so of two processes running side by side during a deploy only
-- one takes an incident.
UPDATE dns_incidents i
SET alert_attempted_at = NOW(), alert_attempts = i.alert_attempts + 1
FROM dns_monitors m
WHERE m.id = i.monitor_id
  AND i.resolved_at IS NULL AND i.alert_count = 0 AND i.alert IS NOT NULL
  AND (i.alert_attempted_at IS NULL OR i.alert_attempted_at <= NOW() - INTERVAL '5 minutes')
  AND m.status = 'down' AND m.alerts_enabled
  AND NOT EXISTS (
    SELECT 1 FROM maintenance_window_monitors mwm
    JOIN maintenance_windows mw ON mw.id = mwm.window_id
    WHERE mwm.monitor_type = 'dns' AND mwm.monitor_id = m.id
      AND mw.starts_at <= NOW() AND (mw.ends_at IS NULL OR mw.ends_at > NOW())
  )
RETURNING i.id, i.monitor_id, m.org_id, i.alert, i.alert_attempts;

-- name: ListDNSIncidents :many
SELECT * FROM dns_incidents WHERE monitor_id = $1 ORDER BY started_at DESC LIMIT 200;

-- name: IncrementDNSIncidentAlertCount :one
UPDATE dns_incidents SET alert_count = alert_count + 1 WHERE id = $1 RETURNING *;

-- name: UndoDNSAlertDelivery :execrows
-- Hands an open incident's down alert back to ClaimDNSAlertRetries: its
-- only delivery was an SMS that failed at the carrier, and so did the Fallback
-- email (PRD alert-delivery). Only while no attempt was made after that SMS,
-- so a later delivery is never taken back; alert_attempted_at stays, so the
-- retry comes 5 minutes after the last attempt.
UPDATE dns_incidents i SET alert_count = 0
FROM dns_monitors m
WHERE i.id = sqlc.arg(id) AND m.id = i.monitor_id AND m.org_id = sqlc.arg(org_id)
  AND i.resolved_at IS NULL AND i.alert_count > 0
  AND i.alert_attempted_at <= sqlc.arg(sms_created_at)::timestamptz;

-- name: DeleteOldDNSChecks :exec
DELETE FROM dns_checks WHERE checked_at < NOW() - INTERVAL '90 days';

-- name: GetDNSDailyStatus90d :many
SELECT
    date_trunc('day', checked_at AT TIME ZONE 'UTC')::date AS day,
    COUNT(*) FILTER (WHERE NOT is_up)                       AS down_count,
    COUNT(*)                                                AS check_count
FROM dns_checks
WHERE monitor_id = $1 AND checked_at >= NOW() - INTERVAL '90 days'
GROUP BY 1;

-- name: GetDNSIncidentDays90d :many
-- Every UTC day one of the monitor's incidents covered, an open one up to today.
SELECT DISTINCT d::date AS day
FROM dns_incidents i,
     generate_series(
         date_trunc('day', GREATEST(i.started_at, NOW() - INTERVAL '90 days') AT TIME ZONE 'UTC'),
         date_trunc('day', COALESCE(i.resolved_at, NOW()) AT TIME ZONE 'UTC'),
         INTERVAL '1 day'
     ) AS d
WHERE i.monitor_id = $1 AND COALESCE(i.resolved_at, NOW()) >= NOW() - INTERVAL '90 days'
ORDER BY 1 ASC;

-- name: GetDNSMonitorPublic :one
SELECT * FROM dns_monitors WHERE id = $1;

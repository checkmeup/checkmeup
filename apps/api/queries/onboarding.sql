-- name: ClaimOnboardingReminders :many
-- Users who signed up between 7 days and 48 hours ago, haven't been reminded
-- and whose org has no monitor of any type (PRD onboarding). Claiming marks
-- them reminded first, so a second process (a deploy) can't send twice; a
-- failed send isn't retried. The 7-day floor keeps accounts older than the
-- feature from getting a reminder long after they signed up.
UPDATE users SET onboarding_reminder_sent_at = NOW()
WHERE users.id IN (
    SELECT u.id FROM users u
    WHERE u.onboarding_reminder_sent_at IS NULL
      AND u.created_at <= NOW() - INTERVAL '48 hours'
      AND u.created_at > NOW() - INTERVAL '7 days'
      AND NOT EXISTS (SELECT 1 FROM cron_monitors m WHERE m.org_id = u.org_id)
      AND NOT EXISTS (SELECT 1 FROM uptime_monitors m WHERE m.org_id = u.org_id)
      AND NOT EXISTS (SELECT 1 FROM ssl_monitors m WHERE m.org_id = u.org_id)
      AND NOT EXISTS (SELECT 1 FROM domain_monitors m WHERE m.org_id = u.org_id)
      AND NOT EXISTS (SELECT 1 FROM port_monitors m WHERE m.org_id = u.org_id)
      AND NOT EXISTS (SELECT 1 FROM dns_monitors m WHERE m.org_id = u.org_id)
    ORDER BY u.created_at
    LIMIT 50
    FOR UPDATE SKIP LOCKED
)
RETURNING users.id, users.email;

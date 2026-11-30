-- `mise run signups`: sign-ups in the production database and how far each got. Read-only,
-- aggregates only, no emails. Piped to psql on the server, so it holds plain SQL.
--
-- The funnel counts orgs, one per sign-up: an org with a monitor of any type, and one with a
-- status page. Both are counted as they are now: monitors and status pages are deleted outright,
-- so an org that created one and deleted it counts as never having had it. The founder's own
-- accounts are counted too.

SELECT count(*) AS users,
       count(*) FILTER (WHERE created_at > now() - interval '7 days') AS last_7d,
       count(*) FILTER (WHERE created_at > now() - interval '30 days') AS last_30d,
       max(created_at) AS latest
FROM users;

WITH monitors AS (
    SELECT org_id FROM cron_monitors
    UNION SELECT org_id FROM uptime_monitors
    UNION SELECT org_id FROM ssl_monitors
    UNION SELECT org_id FROM domain_monitors
    UNION SELECT org_id FROM port_monitors
    UNION SELECT org_id FROM dns_monitors
), funnel AS (
    SELECT o.id, o.created_at,
           EXISTS (SELECT 1 FROM monitors m WHERE m.org_id = o.id) AS has_monitor,
           EXISTS (SELECT 1 FROM status_pages s WHERE s.org_id = o.id) AS has_status_page
    FROM orgs o
)
SELECT p.period AS signed_up,
       count(f.id) AS orgs,
       count(f.id) FILTER (WHERE f.has_monitor) AS with_monitor,
       count(f.id) FILTER (WHERE f.has_status_page) AS with_status_page
FROM (VALUES (1, 'ever', NULL::interval), (2, 'last_30d', interval '30 days'), (3, 'last_7d', interval '7 days'))
     AS p(ord, period, span)
LEFT JOIN funnel f ON p.span IS NULL OR f.created_at > now() - p.span
GROUP BY p.ord, p.period
ORDER BY p.ord;

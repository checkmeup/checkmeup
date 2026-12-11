-- +goose Up

-- PRD expiry-history: every change of an SSL or domain monitor's status, so
-- its status page bar and dashboard strip color each day by what held that
-- day. A trigger writes them rather than the queries, so no path that changes
-- a status (check, pause from a handler or billing, resume) can miss one
-- (ADR database). Pruned after 90 days, keeping each monitor's last change
-- before that, which still holds (ADR limits).
CREATE TABLE ssl_status_changes (
    monitor_id UUID               NOT NULL REFERENCES ssl_monitors(id) ON DELETE CASCADE,
    changed_at TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    status     ssl_monitor_status NOT NULL
);
CREATE INDEX ssl_status_changes_monitor_changed_at ON ssl_status_changes (monitor_id, changed_at);

CREATE TABLE domain_status_changes (
    monitor_id UUID                  NOT NULL REFERENCES domain_monitors(id) ON DELETE CASCADE,
    changed_at TIMESTAMPTZ           NOT NULL DEFAULT NOW(),
    status     domain_monitor_status NOT NULL
);
CREATE INDEX domain_status_changes_monitor_changed_at ON domain_status_changes (monitor_id, changed_at);

-- +goose StatementBegin
CREATE FUNCTION log_ssl_status_change() RETURNS trigger AS $$
BEGIN
    INSERT INTO ssl_status_changes (monitor_id, status) VALUES (NEW.id, NEW.status);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION log_domain_status_change() RETURNS trigger AS $$
BEGIN
    INSERT INTO domain_status_changes (monitor_id, status) VALUES (NEW.id, NEW.status);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER ssl_status_insert AFTER INSERT ON ssl_monitors
    FOR EACH ROW EXECUTE FUNCTION log_ssl_status_change();
CREATE TRIGGER ssl_status_update AFTER UPDATE OF status ON ssl_monitors
    FOR EACH ROW WHEN (OLD.status IS DISTINCT FROM NEW.status) EXECUTE FUNCTION log_ssl_status_change();
CREATE TRIGGER domain_status_insert AFTER INSERT ON domain_monitors
    FOR EACH ROW EXECUTE FUNCTION log_domain_status_change();
CREATE TRIGGER domain_status_update AFTER UPDATE OF status ON domain_monitors
    FOR EACH ROW WHEN (OLD.status IS DISTINCT FROM NEW.status) EXECUTE FUNCTION log_domain_status_change();

-- Today's status starts every existing monitor's history; the days before
-- have no data (PRD expiry-history).
INSERT INTO ssl_status_changes (monitor_id, status) SELECT id, status FROM ssl_monitors;
INSERT INTO domain_status_changes (monitor_id, status) SELECT id, status FROM domain_monitors;

-- +goose Down
DROP TRIGGER domain_status_update ON domain_monitors;
DROP TRIGGER domain_status_insert ON domain_monitors;
DROP TRIGGER ssl_status_update ON ssl_monitors;
DROP TRIGGER ssl_status_insert ON ssl_monitors;
DROP FUNCTION log_domain_status_change();
DROP FUNCTION log_ssl_status_change();
DROP TABLE domain_status_changes;
DROP TABLE ssl_status_changes;

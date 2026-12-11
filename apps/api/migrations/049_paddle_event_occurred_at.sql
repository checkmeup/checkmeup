-- +goose Up

-- When the last Paddle subscription webhook applied to the org occurred, so one
-- that occurred earlier but arrives later (a retry, or out of order) is ignored
-- (PRD billing). NULL until the org's first webhook.
ALTER TABLE orgs ADD COLUMN paddle_event_occurred_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE orgs DROP COLUMN paddle_event_occurred_at;

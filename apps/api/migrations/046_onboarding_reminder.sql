-- +goose Up

-- PRD onboarding: a user still without a monitor two days after signing up
-- gets one reminder email. The worker sets this when it sends it, so the
-- reminder goes out once, across restarts and the two processes running
-- during a deploy. The partial index keeps the worker's lookup on the users
-- not reminded yet.
ALTER TABLE users ADD COLUMN onboarding_reminder_sent_at TIMESTAMPTZ;
CREATE INDEX users_onboarding_reminder_due_idx ON users (created_at) WHERE onboarding_reminder_sent_at IS NULL;

-- +goose Down
DROP INDEX users_onboarding_reminder_due_idx;
ALTER TABLE users DROP COLUMN onboarding_reminder_sent_at;

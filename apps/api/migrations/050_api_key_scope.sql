-- +goose Up

-- PRD mcp-server, ADR auth: a key is read-only or read-write, chosen when it
-- is created. The constant default rewrites no row and holds no long lock,
-- makes every key that exists now read-only, and keeps the release before
-- working on this schema (ADR infrastructure): its INSERT names no scope, and
-- its sqlc reads list their columns, so it never sees this one.
CREATE TYPE api_key_scope AS ENUM ('read_only', 'read_write');
ALTER TABLE api_keys ADD COLUMN scope api_key_scope NOT NULL DEFAULT 'read_only';

-- +goose Down
ALTER TABLE api_keys DROP COLUMN scope;
DROP TYPE api_key_scope;

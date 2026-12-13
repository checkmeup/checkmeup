-- +goose Up

-- PRD accounts, ADR auth: a Google or GitHub account linked to a user, found
-- at sign-in by the provider's own user ID, so a changed email at the provider
-- doesn't matter. One row per provider and provider user; a user may have one
-- of each provider. Not org-scoped: a sign-in looks it up before it knows the
-- org. A user signed up through a provider has an empty password_hash, which
-- stays NOT NULL so the release before still reads every user row.
CREATE TABLE user_identities (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider         TEXT        NOT NULL CHECK (provider IN ('google', 'github')),
    provider_user_id TEXT        NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (provider, provider_user_id),
    UNIQUE (user_id, provider)
);

-- +goose Down
DROP TABLE user_identities;

# Authentication: browser sessions, provider sign-in, API keys, two-factor and org membership

Date: 2026-12-13

A browser session is a short-lived JWT (15 min, HS256, claims `sub` user and `org`) in the `access_token` httpOnly cookie, with a refresh token in the `refresh_token` cookie, stored hashed in the database and rotated on use (7 days). Both cookies are `HttpOnly`, `SameSite=Strict`, `Secure` in production and `Path=/`; `SameSite=Strict` is the CSRF protection, so there is no CSRF token. Browser sessions never use the `Authorization` header. The frontend retries a `401` once through `POST /auth/refresh`; `auth.init()` uses plain `fetch` instead, because a `401` on `/me` at startup just means "not signed in".

Google and GitHub sign-in (PRD accounts) is OAuth 2.0 written on `golang.org/x/oauth2`, with the authorization code flow and PKCE, and the provider's user read from its API (Google's userinfo, GitHub's `/user` and `/user/emails`). A provider is on only when its client ID and secret are set in the environment. The round trip carries a cookie holding the `state`, the PKCE verifier and the sign-up's hand-off (`monitor`, `target`, `plan`), signed with `JWT_SECRET`, expiring in 10 minutes, `HttpOnly`, `Secure` in production and `SameSite=Lax`: the callback is a top-level navigation from the provider's site, on which a `Strict` cookie is never sent. Comparing that `state` on the callback is this flow's CSRF guard; the session cookies the callback sets stay `Strict`.

A provider is linked to a user in `user_identities` (`provider`, `provider_user_id`, `user_id`), unique on the first two, so a sign-in finds its user by the provider's ID and an email changed at the provider doesn't matter. An account made through a provider has an empty `password_hash` until a password reset sets one; bcrypt matches no password against it. It stays `NOT NULL`, not nullable, so the release before, which reads it into a string, still reads every row (ADR infrastructure). A first sign-in whose provider-verified email matches an account links to it, and if that account has a password, linking removes it and revokes its refresh tokens: a password sign-up never verifies the email, so whoever registered it first may not own it.

The public API is for scripts and third-party servers and authenticates with an `X-API-Key` header, never `Authorization`, so the two mechanisms stay visibly apart in code and logs. A key belongs to one org, is shown once, stored hashed, starts with `cmu_live_`, can be revoked at any time and is rate limited on its own (ADR limits). A key's scope (read-only or read-write: an `api_keys.scope` column, chosen when the key is created, read-only unless the user picks read-write) lands with the first write an API key can make, the MCP server's tools that create monitors (PRD mcp-server), not before: while a key can only read, a scope would guard nothing. It is checked per MCP tool, not as a `403` on a non-`GET` request, because every MCP message is a `POST`, reads included; any key can call the reading tools. Keys issued before then become read-only, since they were made when reading was all a key could do; writing takes a new read-write key. The REST public API under `/api/v1/public` stays read-only.

Two-factor sign-in isn't built yet (PRD two-factor-auth). TOTP secrets must be recoverable, so they are to be encrypted in the application with AES-256-GCM under `TOTP_ENCRYPTION_KEY` (32 bytes, base64), the nonce stored with the ciphertext. Backup codes are to be one-way hashed.

A user belongs to exactly one org. Invites aren't built yet (PRD team-management); inviting an email that already has an account, in any org, is to be refused with "This email is already registered".

## Considered options

- A stateless JWT in the `Authorization` header, or a server-side session table: the cookie JWT gives XSS protection with a revocable refresh token.
- `pgcrypto` for TOTP secrets: the key still comes from the application, and it adds a Postgres extension and puts security logic in SQL.
- A cloud KMS for TOTP secrets: the first cloud dependency, for one column.
- Users in several orgs: needs a membership table, an active org in the session and every org-scoped query rechecked; no demand from small teams yet.
- An OAuth library such as goth for provider sign-in: two providers don't need its dozens, and `x/oauth2` is already in the module graph.
- The provider's OpenID Connect ID token, verified with `go-oidc`, for Google: a second dependency, where GitHub has no ID token and both need an API call anyway.
- Keeping the password when linking a provider: leaves a pre-registered impostor signed in; verifying email at sign-up first would also close it, at the cost of a step in the sign-up funnel.
- Refusing a provider whose email matches an account: safe, but the person who signed up with a password couldn't use Google with the same address.

## Consequences

- Access tokens stay valid until they expire even after logout; the 15-minute lifetime bounds that.
- Losing or rotating `TOTP_ENCRYPTION_KEY` breaks every user's 2FA; recovery is disabling 2FA by hand and re-enrolling. Back it up like `JWT_SECRET`.
- Someone invited with an email registered elsewhere needs another email address.
- Someone who signed up with a password and later uses Google or GitHub with that email loses the password and is told by email; a reset sets it again. Revisit if sign-up starts verifying email, which makes keeping the password safe.
- After the callback the browser follows a redirect chain that began on another site, so the page load itself carries no `Strict` cookie; the app's own `fetch` calls do, so the SPA sees the session.

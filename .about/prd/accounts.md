# Accounts: sign-up, sign-in, sessions and password reset

## Problem

Nothing else in Checkmeup works without an account and a session that lasts while someone works.
A developer signing up also has to invent, and later remember, one more password, where the
developer tools they already use let them in with GitHub or Google in one click.

## Users

Anyone who signs up; each new account gets its own org.

## Success signal

A new user goes from the sign-up form to the dashboard in one step and stays signed in across a working day.
A month after provider sign-in ships, at least a quarter of the accounts created that month came
through a provider (counted in the database, from the accounts' linked providers), and accounts
created per week have not fallen.

## Scope

- Sign-up with email, password and accepted terms, creating the user's org.
- Sign-in, sign-out and silent session renewal.
- Password reset by email.
- Signing up and signing in with Google or GitHub (OAuth 2.0), beside the email and password form.
- Rate limits on the sign-up, sign-in and reset endpoints (ADR limits).

## Non-goals

- SSO (SAML, OIDC for a company's own identity provider) and providers other than Google and GitHub.
- Seeing, adding or removing the providers linked to an account in Settings.
- One user in several orgs (ADR auth).

## Anti-goals

- A provider sign-in that lets someone into another person's account through an email the
  provider has not verified.
- A visitor who arrived with a URL to monitor or a paid plan picked loses it by signing up with a
  provider instead of the form.

## Acceptance criteria

- A visitor signs up with a new email and a password of 8+ characters: an org is created and they land on the dashboard, signed in.
  → test: apps/api/internal/handler/auth_test.go "TestSignUp/success sets cookies and persists user"
  → test: apps/web/src/views/SignUpView.test.ts "submits the form, sets the user, and navigates to the dashboard on success"
- Signing up with an email that already has an account fails with an "account exists" message and creates no org.
  → test: apps/api/internal/handler/auth_test.go "TestSignUp/duplicate email returns 409 and leaves no orphan org"
  → test: apps/web/src/views/SignUpView.test.ts "shows an account-exists message on a 409 error"
- A password under 8 characters is refused on sign-up and on reset.
  → test: apps/web/src/views/SignUpView.test.ts "shows a validation error when the password is shorter than 8 characters"
  → test: apps/api/internal/handler/auth_test.go "TestResetPassword/short password rejected"
- Signing up is impossible until the terms are accepted; the submit button stays enabled, and submitting without them says what is missing.
  → test: apps/web/src/views/SignUpView.test.ts "keeps the submit button enabled before terms are accepted, so a submit says what is missing"
  → test: apps/web/src/views/SignUpView.test.ts "shows a validation error when terms are not accepted"
- A wrong password and an unknown email get the same "incorrect email or password" answer.
  → test: apps/api/internal/handler/auth_test.go "TestSignIn/wrong password"
  → test: apps/api/internal/handler/auth_test.go "TestSignIn/unknown email"
  → test: apps/web/src/views/SignInView.test.ts "shows an incorrect credentials message on a 401 error"
- A wrong password leaves the visitor on the page they were on, with its monitor or plan hand-off; it doesn't try to renew a session.
  → test: apps/web/src/api/client.test.ts "does not refresh on a wrong password, so the page and its hand-off stay"
- A correct sign-in sets the session cookies and opens the dashboard.
  → test: apps/api/internal/handler/auth_test.go "TestSignIn/success"
  → test: apps/web/src/views/SignInView.test.ts "submits credentials, sets the user, and navigates to the dashboard on success"
- Signing out clears the cookies and revokes the refresh token.
  → test: apps/api/internal/handler/auth_test.go "TestSignOut"
- When the access token expires mid-session, the next request renews the session once and succeeds; a used refresh token is refused.
  → test: apps/web/src/api/client.test.ts "on a 401, refreshes the session and retries the original request once"
  → test: apps/api/internal/handler/auth_test.go "TestRefresh/rotates the refresh token and rejects reuse"
- When the session can't be renewed, the user is sent to sign-in.
  → test: apps/web/src/api/client.test.ts "clears the auth store and redirects to sign-in when the refresh itself fails"
- Requesting a reset for any email shows the same confirmation, whether or not the account exists.
  → test: apps/api/internal/handler/auth_test.go "TestForgotPassword/unknown email still returns 204 (no enumeration)"
  → test: apps/web/src/views/ForgotPasswordView.test.ts "shows the same confirmation message even when the request fails"
- A reset link works once, within an hour; using it sets the new password and signs the user out everywhere.
  → test: apps/api/internal/handler/auth_test.go "TestResetPassword/rotates password and revokes existing sessions"
  → test: apps/api/internal/handler/auth_test.go "TestResetPassword/invalid token"
- An expired or used reset link shows an "expired link" message.
  → test: apps/web/src/views/ResetPasswordView.test.ts "shows an expired-link message on a 400 error"
- A sixth sign-up from one IP within an hour, an eleventh sign-in within 10 minutes, or a fourth reset request within 10 minutes gets `429` with `Retry-After`.
  → test: apps/api/internal/server/server_test.go "TestRoutes_AuthEndpointsAreRateLimitedPerIP/a sixth sign-up within an hour gets 429"
  → test: apps/api/internal/server/server_test.go "TestRoutes_AuthEndpointsAreRateLimitedPerIP/an eleventh sign-in within 10 minutes gets 429"
  → test: apps/api/internal/server/server_test.go "TestRoutes_AuthEndpointsAreRateLimitedPerIP/a fourth reset request within 10 minutes gets 429"
- With a provider's client ID and secret configured, the sign-in and sign-up pages show "Continue with Google" and "Continue with GitHub" above the form; a provider without them shows no button.
  → test: apps/api/internal/handler/oauth_test.go "TestOAuthProviders/lists only the providers with a client ID and secret"
  → test: apps/web/src/components/ProviderButtons.test.ts "shows a button for each provider that is on, carrying the hand-off"
  → test: apps/web/src/components/ProviderButtons.test.ts "shows nothing when no provider is on"
- On the sign-in and sign-up pages, the provider this browser last signed in with comes first and is marked "Last used"; the others keep their order.
  → test: apps/web/src/components/ProviderButtons.test.ts "puts the provider this browser last used first, marked"
  → test: apps/web/src/lib/lastSignIn.test.ts "puts the last used provider first and keeps the rest in order"
- A visitor with no account continues with a provider that returns a verified email: a user with that email and no password, and its org, are created; they land on the terms page, and after accepting it on the dashboard.
  → test: apps/api/internal/handler/oauth_test.go "TestOAuthCallback/a new visitor gets an account with no password and goes past the terms page"
  → test: apps/web/src/lib/providerSignIn.test.ts "goes on to an app path"
- A visitor whose provider's verified email matches an existing account (compared case-insensitively) is signed into that account and the provider is linked to it. If the account had a password, linking removes it, ends every other session and emails the address that the provider was linked and how to set a password again: a password sign-up never proved the email, so someone else may have registered it.
  → test: apps/api/internal/handler/oauth_test.go "TestOAuthCallback/a verified email that matches an account links it and removes its password"
- A provider user ID already linked to one account signs into that account, even when the verified email now matches another; a verified email whose account already has a different ID from the same provider linked signs nobody in, and the page the visitor started on says so.
  → test: apps/api/internal/handler/oauth_test.go "TestOAuthCallback/an email whose account has another ID from the same provider is refused"
  → test: apps/web/src/lib/providerSignIn.test.ts "explains an email already linked to another account of the provider"
- A new account made through a provider gets the welcome email, and GA4's `sign_up` event carries the provider as its `method`.
  → test: apps/web/src/lib/analytics.test.ts "trackSignUp() names the provider an account was made through"
- Signing in again with a linked provider finds the account by the provider's user ID, so it still works after the email at the provider changes.
  → test: apps/api/internal/handler/oauth_test.go "TestOAuthCallback/a linked provider finds its account by ID after the email changes"
- A provider that returns no verified email (Google `email_verified` false; GitHub no verified primary email) signs nobody in, creates nothing, and the page the visitor started on says the provider has no verified email.
  → test: apps/api/internal/handler/oauth_test.go "TestOAuthCallback/no verified email signs nobody in and creates nothing"
  → test: apps/api/internal/handler/oauth_test.go "TestFetchGitHubUser/takes the primary email, not another verified one"
  → test: apps/web/src/lib/providerSignIn.test.ts "names the provider whose email is unverified"
- A callback whose `state` is missing, doesn't match the one set when the visitor left, or is older than 10 minutes, and a provider error such as the visitor cancelling, sign nobody in and return to the page the visitor started on (sign-up or sign-in), with its monitor or plan hand-off, saying "Signing in with Google (or GitHub) didn't finish. Try again."
  → test: apps/api/internal/handler/oauth_test.go "TestOAuthCallback/a bad, missing or expired state and a provider error sign nobody in"
  → test: apps/web/src/lib/providerSignIn.test.ts "says a sign-in that failed or was cancelled did not finish"
  → test: apps/api/internal/handler/oauth_test.go "TestOAuthFailReturnsToStartingPage/a cancelled sign-up goes back to sign-up with its hand-off"
  → test: apps/web/src/views/SignUpView.test.ts "says why a Google or GitHub sign-up came back refused"
- A URL to monitor (`monitor`, `target`) or a plan (`plan`) on the sign-up page survives the round trip to the provider: after the terms page the monitor is created or the plan's checkout opens, as after the form.
  → test: apps/api/internal/handler/oauth_test.go "TestOAuthCallback/a new visitor gets an account with no password and goes past the terms page"
  → test: apps/web/src/lib/providerSignIn.test.ts "carries the monitor hand-off and the plan to the start route"
  → test: apps/web/src/lib/signUpDestination.test.ts "creates the monitor a hand-off names, after the form or a provider alike"
  → test: apps/web/src/lib/signUpDestination.test.ts "opens a paid plan's checkout when there is no monitor hand-off"
- Password sign-in to an account without a password gets the same "incorrect email or password" answer; a password reset sets one.
  → test: apps/api/internal/handler/oauth_test.go "TestOAuthCallback/a verified email that matches an account links it and removes its password"
  → test: apps/api/internal/handler/auth_test.go "TestResetPassword/rotates password and revokes existing sessions"
- An eleventh provider sign-in start, or an eleventh callback, from one IP within 10 minutes gets `429` with `Retry-After`, a limit of its own beside the password sign-in's.
  → test: apps/api/internal/server/server_test.go "TestRoutes_ProviderSignInIsRateLimitedPerIP/an eleventh request within 10 minutes gets 429: /api/v1/auth/oauth/google/start"
  → test: apps/api/internal/server/server_test.go "TestRoutes_ProviderSignInIsRateLimitedPerIP/an eleventh request within 10 minutes gets 429: /api/v1/auth/oauth/google/callback"

---
title: Activating Google and GitHub sign-in
type: reference
status: active
updated: 2026-12-13
tags: [auth, oauth, ops]
---

# Activating Google and GitHub sign-in

The code is ready ([PRD accounts](../../.about/prd/accounts.md), [ADR auth](../../.about/adr/auth.md)): a provider's "Continue with …" button appears on the sign-in and sign-up pages once its client ID and secret are set, and stays hidden until then. What's left is registering an OAuth app with each provider, which only the account holder can do.

The callback URL is `<APP_URL>/api/v1/auth/oauth/<provider>/callback`:

| | Production | Local dev |
|---|---|---|
| Google | `https://checkmeup.net/api/v1/auth/oauth/google/callback` | `http://localhost:5173/api/v1/auth/oauth/google/callback` |
| GitHub | `https://checkmeup.net/api/v1/auth/oauth/github/callback` | `http://localhost:5173/api/v1/auth/oauth/github/callback` |

## Google

1. [Google Cloud Console](https://console.cloud.google.com/) → a project for Checkmeup → **APIs & Services → OAuth consent screen**: external, app name "Checkmeup", support email, logo, the home page `https://checkmeup.net`, privacy `https://checkmeup.net/privacy`, terms `https://checkmeup.net/terms`, authorized domain `checkmeup.net`. Scopes: `openid` and `.../auth/userinfo.email` only, which need no Google verification review. Publish the app (out of "Testing"), or only test users can sign in.
2. **Credentials → Create credentials → OAuth client ID** → Web application. Authorized redirect URIs: both Google URLs above (a second client for dev works too). No JavaScript origins are needed: the flow is server-side.
3. Copy the client ID and secret into `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`.

## GitHub

1. Under the `checkmeup` organization (so the consent screen says Checkmeup, not a person): **Settings → Developer settings → OAuth Apps → New OAuth App**. Homepage `https://checkmeup.net`, callback the production GitHub URL above. GitHub allows one callback URL per app, so make a second app for local dev with the localhost URL.
2. **Generate a new client secret**; copy the client ID and secret into `GH_CLIENT_ID` and `GH_CLIENT_SECRET`. Not `GITHUB_…`: GitHub refuses Actions secrets whose names start with `GITHUB_`. The app asks for `user:email` at sign-in, to read the verified primary email.

## Where the values go

- Production: four GitHub Actions secrets on `checkmeup/checkmeup` (`gh secret set GOOGLE_CLIENT_ID`, and so on). `release.yml` passes them to `kamal deploy`, which hands them to the app through `.kamal/secrets` and `config/deploy.yml`; the next deploy turns the buttons on.
- Local dev: the same four names in `apps/api/.env` (`.env.example` lists them), with the dev apps' values.

## Checking it

Open `/sign-in`: a button per configured provider. Sign in with a provider account whose email has no Checkmeup account: you land on the terms page, then the dashboard. `GET /api/v1/auth/providers` lists the providers that are on.

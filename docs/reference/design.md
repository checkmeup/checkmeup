---
title: Design System v4 (Stripe-inspired Hybrid)
type: reference
status: active
updated: 2026-12-12
tags: [design, tokens, colors, logo, stripe-ux]
---

# Design System v4 — Checkmeup

## 1. Core Philosophy: Showcase vs. Workspace

We separate the **Marketing Showcase** (landing, pricing, about) from the **Application Workspace** (dashboard, incidents, public status pages):

- **Marketing Showcase:** Light-first (`data-theme="light"` by default). Uses architectural grid lines, subtle surface elevation, and interactive mini-UI product previews inside cards.
- **Application Workspace:** Dense, high-contrast operational UI (supports both light and dark themes), sorting problems first with flat bordered tables.

The showcase palette applies only to the public pages (every page in `LandingLayout`): `<html>` carries `data-showcase` beside `data-theme="light"`, set in the prerendered HTML by `scripts/prerender.mts` and on mount by `lib/theme.ts`, and `style.css`'s `:root[data-showcase]` block overrides the light theme's neutrals with the values below. The app and the public status page keep their own light and dark palettes ([PRD theme](../../.about/prd/theme.md)). In those, `--surface` and `--surface-subtle` share one value.

## 2. Logo Assets (Unchanged)

All logo files remain untouched in `apps/web/src/assets/` and `apps/web/public/img/`:

- `public/img/logo-light.svg` — Default for Marketing Showcase & light surfaces (`#333333` wordmark).
- `public/img/logo-dark.svg` — For dark surfaces & dark terminal islands (`#DDDDDD` wordmark).
- `assets/logo-icon.svg` — Favicon and square placements (`#1D9E75` checkmark + `#0F6E56` bracket).

## 3. Color Palette & Elevation Tokens

### Brand Greens (`@theme` in `style.css`)

- `--color-green-100`: `#D3F5E9`
- `--color-green-300`: `#4DC9A0`
- `--color-green-500`: `#1D9E75` (Brand pulse, active indicators)
- `--color-green-700`: `#0F6E56` (Primary buttons, links, active borders)
- `--color-green-900`: `#08392E`

### Light Theme Neutrals (Default for Public Pages)

- `--bg`: `#F6F9FC` (Stripe-style cool off-white canvas so pure white cards pop naturally)
- `--surface`: `#FFFFFF` (Elevated cards, interactive UI previews, pricing tiers)
- `--surface-subtle`: `#EFF3F7` (Table headers, secondary pills, hover states)
- `--border`: `#E3E8EE` (Crisp `1px` architectural grid rules and card outlines)
- `--border-strong`: `#CBD5E1` (Input borders and secondary button outlines)
- `--text-strong`: `#0A2540` (Deep slate ink for headings — softer and richer than pure black)
- `--text`: `#425466` (Readable slate body copy)
- `--text-muted`: `#697386` (Captions, metadata, timestamps — WCAG AA compliant)

### Dark Theme & Terminal Islands

- Keep existing dark tokens (`--bg: #0E1211`, `--surface: #131816`, `--border: #232A27`, `--text: #ECF0EE`) for the authenticated dashboard toggle.
- **Terminal & Code Islands (`--terminal-*`):** Always dark (`#0A2540` background, `#1E293B` header bar, `#E2E8F0` code text) even on light marketing pages to create high-contrast focal points.

### Semantic Status Colors (WCAG AA)

- `--status-up`: `#12805F` (Light) / `#3FBF8F` (Dark)
- `--status-degraded`: `#A86200` (Light) / `#EBAE4A` (Dark)
- `--status-down`: `#C93A2E` (Light) / `#F0605A` (Dark)
- `--status-down-wash`: `#FBE6E4` (Light) / `#3A1A18` (Dark)
- `--status-paused`: `#6F7873` (Light) / `#7A847F` (Dark)

### Elevation & Atmosphere (New in v4)

- `--shadow-card`: `0 2px 5px -1px rgba(10, 37, 64, 0.05), 0 1px 3px -1px rgba(10, 37, 64, 0.04)`
- `--shadow-card-hover`: `0 10px 25px -5px rgba(10, 37, 64, 0.08), 0 4px 10px -3px rgba(10, 37, 64, 0.04)`
- `--hero-mesh`: Subtle top-right radial wash (`radial-gradient(circle at 85% 15%, rgba(29, 158, 117, 0.10), rgba(15, 110, 86, 0.03) 45%, transparent 70%)`) — strictly subtle, never neon.

## 4. Typography (`Geist` + `Geist Mono`)

- **Sans (`Geist`):**
  - Hero H1: `clamp(2.5rem, 4.5vw, 3.75rem)`, weight `600`, line-height `1.08`, tracking `-0.035em`, color `--text-strong`.
  - Section H2: `clamp(1.75rem, 3vw, 2.25rem)`, weight `600`, tracking `-0.025em`.
  - Body: `1rem`–`1.0625rem`, line-height `1.6`, color `--text`.
- **Mono (`Geist Mono`):**
  - Mandatory for cron schedules (`0 3 * * *`), UTC timestamps, latency (`142ms`), HTTP codes (`200 OK`), and HMAC signatures. Use `tabular-nums` on all counters and pricing tables.

## 5. Layout & Component Rules

1. **Architectural Grid:** Wrap marketing sections in a `max-w-[1140px] mx-auto` container with subtle `1px solid var(--border)` vertical guide rails and clean horizontal section dividers.
2. **Interactive Mini-UIs over Static Icons:**
   - Replace static feature tables on the landing page with a **Bento Grid (3×2)** of elevated `--surface` cards (`rounded-xl border border-[var(--border)] shadow-[var(--shadow-card)]`).
   - Every card must embed a miniature, realistic UI preview (e.g., cron grace timeline, latency sparkline, SSL countdown bar, TCP port console log, DNS record diff).
3. **Interactive Hero Sandbox:**
   - Two-column Hero: Left side holds value proposition, primary CTA (`#0F6E56`), and copyable `crontab` snippet; Right side holds a live interactive ping simulator (`Ping OK` vs `Missed Ping` toggle) connected to the 90-day `CheckStrip.vue` with `radix-vue` tooltips.
4. **SSR / Prerender Safety:**
   - All public marketing pages prerender to static HTML during `vite build`. Default to light theme in static HTML and guard any browser-only timers/observers inside `onMounted()`.
5. **Go Server-Rendered Compatibility:**
   - Keep `status_public.go` and `status_public_badges.go` hex values synced with the Light Status tokens above.

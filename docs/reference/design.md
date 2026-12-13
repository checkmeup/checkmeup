---
title: Design System v5
type: reference
status: active
updated: 2026-12-13
tags: [design, tokens, colors, typography, components, logo]
---

# Design System v5 — Checkmeup

The single source for how Checkmeup looks. Every value here is a token in
[`apps/web/src/style.css`](../../apps/web/src/style.css), and every token there is here. A page uses tokens
and the components in §7, never a literal: no hex, no `text-[13px]`, no `rounded-[10px]`,
no `tracking-[…]` (CLAUDE.md, Don't). A value the scale lacks is a change to this file first.

## 1. Two surfaces

- **Showcase**: the public pages, every page in `LandingLayout`, and the sign-up, sign-in and
  password pages in `AuthLayout`. Always light ([PRD theme](../../.about/prd/theme.md)):
  `<html>` carries `data-theme="light"` and `data-showcase`, set in the prerendered HTML by
  `scripts/prerender.mts` and on mount by `lib/theme.ts`. A cool slate palette, elevated white cards
  with soft shadows, the product shown in mini-UIs.
- **Workspace**: the app and the public status page. Light and dark themes. Dense, flat: cards and
  tables are bordered, not shadowed; problems sort first.

Both share one type scale, one radius scale, one spacing scale and the same components. Only the
color tokens differ, by palette.

## 2. Color

Write a token as `bg-[var(--token)]`, never `bg-[--token]` (it compiles to invalid CSS here).

### Neutrals

| Token | Role | Dark | Light | Showcase |
|---|---|---|---|---|
| `--bg` | Page canvas | `#0e1211` | `#ffffff` | `#f6f9fc` |
| `--surface` | Cards, tables, panels | `#131816` | `#f7f9f7` | `#ffffff` |
| `--surface-subtle` | Table headers, inset panels | `#131816` | `#f7f9f7` | `#eff3f7` |
| `--surface-raised` | Hover, selected tab, inline code, chips | `#1a201e` | `#f1f4f1` | `#e9eef4` |
| `--segment-selected` | The selected segment of a segmented control, lifted off its track | `#262d2a` | `#ffffff` | `#ffffff` |
| `--border` | Dividers, card outlines | `#232a27` | `#e4e8e4` | `#e3e8ee` |
| `--border-strong` | Input and secondary-button outlines | `#323b37` | `#d6dcd7` | `#cbd5e1` |
| `--text-strong` | Headings, key figures | `#ecf0ee` | `#111714` | `#0a2540` |
| `--text` | Body copy, table cells | `#ecf0ee` | `#111714` | `#425466` |
| `--text-dim` | Secondary copy: descriptions, labels, leads | `#9aa39e` | `#59625d` | `#56657a` |
| `--text-muted` | Tertiary: metadata, timestamps, placeholders | `#7a847f` | `#656e69` | `#5f6b7e` |

In the workspace `--text` equals `--text-strong`; the showcase sets body copy a step softer. Every
text token meets AA (4.5:1) on `--bg`, `--surface` and `--surface-subtle` of its palette; green text on
`--accent-wash` is `--accent`, which keeps AA there, not `--status-up`, which does not.

### Accent

The brand scale (`--color-green-100` … `-900`: `#d3f5e9`, `#4dc9a0`, `#1d9e75`, `#0f6e56`, `#08392e`)
never changes; pages use the semantic tokens, which pick a step per theme.

| Token | Role | Dark | Light and showcase |
|---|---|---|---|
| `--accent` | Primary buttons, links, focus rings | green-300 | green-700 |
| `--accent-hover` | Hover of the above | `#6ee7b7` | `#0c5e49` |
| `--on-accent` | Text and icons on `--accent` | `#06201a` | `#ffffff` |
| `--accent-wash` | Icon badges, pills, progress tracks | green-300 at 12% | green-700 at 10% |
| `--accent-wash-dim` | A fainter wash | green-300 at 6% | green-700 at 5% |
| `--cta-border` | The CTA banner's tinted border | green-500 at 25% | same |

### Status

| Token | Dark | Light and showcase |
|---|---|---|
| `--status-up` | `#3fbf8f` | `#12805f` |
| `--status-degraded` | `#ebae4a` | `#8f5300` |
| `--status-down` | `#f0605a` | `#b8322a` |
| `--status-down-wash` | `#3a1a18` | `#fbe6e4` |
| `--status-paused` | `#7a847f` | `#6f7873` |
| `--on-status-down` | `#1a0807` | `#ffffff` |
| `--tick-up` | `#2f6e58` | `#a9dcc7` |
| `--tick-empty` | `#1c2220` | `#ebeeeb` (showcase `#e6ebf1`) |

Each status color reads as text on `--bg` at AA. A minor incident uses `--status-paused`, a major
one `--status-degraded`, a critical one `--status-down`. The public status page
(`status_public.go`) and the SVG badges (`status_public_badges.go`) are rendered by Go and copy the
light values; change them there in the same commit.

### Terminal and chrome

| Token | Role | Dark | Light | Showcase |
|---|---|---|---|---|
| `--terminal-bg` | Code and terminal panels; dark in every theme | `#1a201e` | `#111714` | `#0a2540` |
| `--terminal-header` | The panel's title bar | `#232a27` | `#1c2220` | `#1e293b` |
| `--terminal-text` | Code | `#ecf0ee` | same | `#e2e8f0` |
| `--terminal-dim` | Comments, prompts | `#9aa39e` | same | same |
| `--terminal-down` | A failure in a terminal | `#f0605a` | same | same |
| `--terminal-accent` | Commands, success | green-300 | same | same |
| `--nav-bg` | Header under `backdrop-blur` | `--bg` at 88% | same | same |

## 3. Typography

**Geist** for everything, **Geist Mono** for machine values: cron schedules (`0 3 * * *`),
timestamps, latency (`142ms`), HTTP codes, URLs, tokens and signatures. Counters, prices and table
figures add `tabular-nums`.

### Scale

One class sets size, line height, tracking and, for headings, weight. Never add a `leading-[…]` or
`tracking-[…]` beside it.

| Class | Size | Line height | Tracking | Weight | Use |
|---|---|---|---|---|---|
| `text-2xs` | 11px | 1.45 | — | — | Chart axes, micro metadata |
| `text-xs` | 12px | 16px | — | — | Captions, badges, table metadata |
| `text-ui` | 13px | 1.5 | — | — | Dense UI: table cells' second line, tabs, footnotes |
| `text-sm` | 14px | 20px | — | — | Workspace body, buttons, inputs (`text-base` below `sm`, so iOS Safari doesn't zoom on focus), table cells |
| `text-md` | 15px | 1.6 | — | — | Showcase body copy |
| `text-base` | 16px | 1.6 | — | — | Long-form prose (blog, docs, legal) |
| `text-lead` | 17px | 1.6 | — | — | Showcase lead paragraph under a hero |
| `text-title` | 22px | 1.25 | -0.02em | 600 | Section and card headings |
| `text-heading` | 26px | 1.2 | -0.025em | 600 | Docs, auth and FAQ page titles |
| `text-page` | 30 → 34px | 1.1 | -0.03em | 600 | Workspace page titles, showcase section headings, plan prices |
| `text-hero` | 34 → 44px | 1.08 | -0.035em | 600 | Workspace detail-page titles and the dashboard headline, blog post titles, the CTA banner |
| `text-display` | 44 → 60px | 1.04 | -0.04em | 600 | Showcase page heroes: home, pricing, and every `PageHero` (docs, FAQ, tools) |

`text-page`, `text-hero` and `text-display` are fluid (`clamp()` between the two sizes, over 390 →
1200px viewport), so a heading needs no breakpoint variant. `text-lg` (18px), `text-xl` (20px) and
Tailwind's larger steps are not part of the scale. Two sizes sit outside it: the 404 page's numeral
(`text-8xl`), and the hero sandbox's crontab line, which scales with its panel (`cqi`) to stay on
one line. A heading's measure is `max-w-4xl`, and an `h1` or `h2` that wraps balances its lines
(`text-wrap: balance` in `style.css`), so none ends on a lone word.

### Weights

`font-medium` (500) for UI labels, buttons, table names, nav; `font-semibold` (600) for headings and
emphasis; `font-normal` otherwise. No `font-bold`, no `font-light`.

## 4. Radius

| Class | Value | Use |
|---|---|---|
| `rounded-xs` | 2px | Check-strip ticks |
| `rounded-sm` | 4px | Inline code, keyboard keys, tiny badges |
| `rounded-md` | 6px | Segments inside a segmented control, chips, nav items |
| `rounded-lg` | 10px | Buttons (every size), inputs, selects, menus, segmented controls, popovers |
| `rounded-xl` | 14px | Cards, tables, panels, dialogs |
| `rounded-2xl` | 18px | Showcase frames that hold a whole mini-UI (the hero panel, pricing tiers) |
| `rounded-full` | — | Pills, status dots, avatars, toggles |

A nested element's radius is smaller than its container's.

## 5. Elevation

| Token | Value (showcase) | Use |
|---|---|---|
| `--shadow-sm` | `0 1px 2px rgb(10 37 64 / 8%)` | A control lifted off its track: the selected segment, a toggle knob |
| `--shadow-card` | `0 2px 5px -1px rgb(10 37 64 / 5%), 0 1px 3px -1px rgb(10 37 64 / 4%)` | Showcase cards at rest |
| `--shadow-card-hover` | `0 10px 25px -5px rgb(10 37 64 / 8%), 0 4px 10px -3px rgb(10 37 64 / 4%)` | Showcase cards on hover |
| `--shadow-pop` | `0 16px 40px rgb(0 0 0 / 18%)` | Menus, popovers, dialogs, the cookie banner |
| `--hero-mesh` | a faint green tint, a wash behind the sandbox and a fainter one under the headline (anchored to the 1200px column, not the window), fading into `--bg` at the bottom | The home hero's background only |
| `--cta-panel` | the brand's deep green (green-900 to a shade lighter, 135°), a glow behind the form and a fainter one at the bottom left | The closing `CtaBanner`'s panel only |

In the workspace `--shadow-card` and `--shadow-card-hover` are `none`: workspace cards are flat with
a border. `--shadow-sm` and `--shadow-pop` exist in every theme (dark values use black at a higher
alpha).

## 6. Layout

- **Containers**: `max-w-page` (1200px) for every page's outer frame, showcase and workspace;
  `max-w-reading` (680px) for reading columns, leads and forms; `max-w-narrow` (560px) for auth
  cards and dialogs. Tailwind's `max-w-prose` (65ch) is not used.
- **Spacing** is Tailwind's 4px scale; a card's padding is `p-5`, `p-6` for a showcase feature card.
- **Showcase grid**: sections sit inside `max-w-page` on the one `--bg`, set apart by spacing and
  their headings, with no hairline between them: a full-width line on the same background drew
  the eye to the empty margins and, with each section's own padding, left a blank band. Hairlines
  stay where they group content inside a block (table rows, a card's header, the rows of an
  editorial list such as About or Terms), under the sticky header and over the footer, which sits
  on `--surface` to end the page. On the homepage the gap between two sections' content is 112px
  (`py-12 sm:py-14` each). The page closes on `CtaBanner`, a `--cta-panel` panel: the brand's
  green, not the terminal's navy, which read as a black slab at the page's foot. Its one bright
  thing is a white button with `--color-green-900` text, dimmed on hover; on the homepage the
  hero's URL field again, translucent (`--color-green-100` at 10%, its border at 25%), with the
  hero's note and cron link under it, text in `--color-green-100`. The feature section is a grid
  of elevated cards, each holding a small real UI (cron grace timeline, latency sparkline, SSL
  countdown, port log, DNS diff), never an icon.
- **Homepage order** follows the hero's outage (ADR product): the hero, what the outage sends
  (alerts), what the client sees of it (status page), the six monitor types, pricing, the founder,
  the closing banner. Under the pricing table, after the line on what every plan has, a card
  answers the comparison a freelancer makes first, "Coming from UptimeRobot?": three reasons in a
  row (a column on phones) beside a "Full comparison →" link, the reasons copied from
  `content/alternatives.ts`, whose sources date them.
- **Prerender safety**: public pages prerender to static HTML at `vite build`; browser-only timers
  and observers start in `onMounted()`.

## 7. Components and recipes

`apps/web/src/components/ui/`. Use these instead of rebuilding them from classes.

| Component | Variants | Notes |
|---|---|---|
| `Button` | `default`, `secondary`, `ghost`, `destructive`, `link` × `sm`, `default`, `lg`, `icon` | Every clickable that looks like a button. A raw `<button>` only for a custom control: a segment, a toggle, a menu row, a disclosure |
| `Input`, `Label` | — | A bare `<select>` or `<textarea>` gets the same look from `style.css`'s base layer |
| `StatusLabel` | per monitor tone | Dot plus word in the status colors; an "up" label stays quiet |

Patterns too varied in layout for a component are recipes, written out in full:

- **Card**: `rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5`, plus
  `shadow-[var(--shadow-card)]` on the showcase (the token is `none` in the workspace, so a shared
  component can always carry it), and `hover:shadow-[var(--shadow-card-hover)]` when it links.
- **Pill**: `rounded-full border border-[var(--border)] bg-[var(--surface)] px-3 py-1 text-xs`,
  mono for machine values; on an accent, `bg-[var(--accent-wash)] text-[var(--accent)]`, no border.
- **Segmented control**: a `rounded-lg bg-[var(--surface-subtle)] p-1` track; segments
  `rounded-md text-ui`, `min-h-10 sm:min-h-8`, `aria-pressed` on each; the selected one
  `bg-[var(--segment-selected)] shadow-[var(--shadow-sm)]`, which in the dark is lighter than the track
  (`--bg` there sank below it).
- **Inline code**: the `inline-code` utility in `style.css`.
- **Long page** (docs, FAQ): `PageHero`, then `SectionNav` (`components/SectionNav.vue`) beside a
  `max-w-reading` column of `scroll-mt-24` sections headed `text-title`, prose `text-base` in
  `--text`, code in a `--terminal-bg` panel. The nav marks the section being read.
- **Hit area**: the `hit-area` utility in `style.css` grows a text link's tap target to about 40px
  tall (WCAG 2.5.8) with an invisible box 10px above and below, without moving anything; put it
  on every standalone "… →" link and on small controls such as a slider thumb. A segment in a
  segmented control is `min-h-10` on phones instead.

## 8. Logo

Files in `apps/web/public/img/` and `apps/web/src/assets/`, never redrawn:

- `public/img/logo-light.svg`: light surfaces (wordmark `#333333`).
- `public/img/logo-dark.svg`: dark surfaces and terminal panels (wordmark `#DDDDDD`).
- `assets/logo-icon.svg`: favicon and square placements (`#1D9E75` check, `#0F6E56` bracket).
- The status badge (`apps/api/internal/handler/status_public_badges.go`) carries the same mark
  in white, 14px, on its `--color-green-900` label segment: an SVG served on its own can't link a
  file, so the paths are copied there. Change them together.

## 9. Checking

- `apps/web/src/designTokens.test.ts` (part of `bun run test`) fails on a literal font size,
  tracking, radius, shadow or hex color in a `.vue` or `.ts` file, or a token missing its `var()`.
- A visual change is checked in a browser at 390 and 1440px, the workspace in both themes.

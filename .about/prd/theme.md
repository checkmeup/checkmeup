# Light and dark theme

## Problem

The app was dark-only; some people work better, or in brighter rooms, with a light interface. The public pages are the product's showcase, though, and a visitor whose OS is dark saw them in a look they weren't designed for (Design System v4, `docs/reference/design.md`).

## Users

Everyone using the app or the marketing site.

## Success signal

In the app the chosen theme applies everywhere instantly and is still there on the next visit, with no flash of the other one. Every public page looks the same to every visitor: light, with no flash of the dark theme.

## Scope

- A light palette for every neutral, accent and status design token, each status color readable as text (WCAG AA) on its theme's background; only the raw brand green scale is the same in both themes.
- The public pages are always light, whatever theme the visitor saved or their OS prefers: home, pricing, docs, FAQ, blog and its posts, changelog, about, the legal pages, the free tools, the monitor-type and "alternative to" pages, and the 404 page. They use the light theme with the neutrals of Design System v4's showcase palette ("Light Theme Neutrals" in `docs/reference/design.md`) and its terminal colors; status and accent colors stay the light theme's. Their prerendered HTML must already be light, with the light logo.
- A switch in Settings, in the app shell and on the public status page; the marketing header has none.
- The choice kept per browser; first-time visitors follow the OS setting. It applies to the app, the accept-terms page and the public status page. The sign-up, sign-in and password pages are light like the public pages, the step after them (since 2026-12-13: a dark sign-up after a light homepage broke the funnel's look).

## Non-goals

- Syncing the preference across devices.
- The showcase palette in the app or on the public status page: both keep their light and dark palettes.

## Anti-goals

- Visiting a public page changes the saved theme, or leaves the app light after going back to it.

## Acceptance criteria

- Settings shows the current theme and switches it on click, without a reload.
  → test: apps/web/src/views/SettingsView.test.ts "renders the appearance section with the current theme highlighted"
  → test: apps/web/src/views/SettingsView.test.ts "switches the theme when a theme button is clicked"
- A returning visitor gets their saved theme before the first paint.
  → test: apps/web/scripts/theme-init.test.ts "runs as a blocking script in <head>, before the body is painted"
  → test: apps/web/scripts/theme-init.test.ts "gives a returning visitor their saved theme, whatever the OS's preference"
- A first-time visitor gets the theme matching their OS's `prefers-color-scheme`.
  → test: apps/web/scripts/theme-init.test.ts "runs as a blocking script in <head>, before the body is painted"
  → test: apps/web/scripts/theme-init.test.ts "gives a first-time visitor the theme matching the OS's prefers-color-scheme"
- A visitor who saved the dark theme, or whose OS prefers dark, opens a public page's prerendered HTML: the page is light in the showcase palette before the first paint, and shows the light logo.
  → test: apps/web/scripts/theme-init.test.ts "keeps a public page light before the first paint, whatever was saved or the OS prefers"
  → test: apps/web/scripts/theme-init.test.ts "keeps the 404 page light at any path"
  → test: apps/web/scripts/prerender.test.ts "marks every page light with the path it was rendered for, and the 404 page for any path"
  → test: apps/web/scripts/prerender.test.ts "shows the light logo on every page"
- A visitor with the dark theme saved goes from the app to a public page and back without a reload: the public page is light, the app is dark again, and the saved theme is still dark.
  → test: apps/web/src/layouts/LandingLayout.test.ts "turns the page light while mounted and gives back the saved theme after, without saving light"
  → test: apps/web/src/layouts/LandingLayout.test.ts "stays light when the next public page mounts before the last one unmounts"
  → test: apps/web/scripts/theme-init.test.ts "gives an app route their saved theme though the server sends it the prerendered homepage"
- The marketing header has no theme switch.
  → test: apps/web/src/layouts/LandingLayout.test.ts "shows the light logo and no theme switch"

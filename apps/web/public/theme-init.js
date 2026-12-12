// Set the theme before first paint to avoid a flash of the wrong theme.
// Mirrors the logic in src/lib/theme.ts — keep both in sync if this changes.
// Externalized (rather than inline in index.html) so the CSP script-src can
// stay 'self'-only without an 'unsafe-inline' carve-out.
//
// A prerendered public page is always light (PRD theme): scripts/prerender.mts
// marks its <html> with data-showcase set to the path it was rendered for, or
// "*" on the 404 page. The mark counts only at that path, because the server
// also sends the prerendered homepage (dist/index.html) to every app route,
// which takes the saved theme instead.
;(function () {
  var root = document.documentElement
  var page = root.getAttribute('data-showcase')
  if (page === '*' || page === location.pathname) {
    root.dataset.theme = 'light'
    return
  }
  root.removeAttribute('data-showcase')
  var stored = localStorage.getItem('theme')
  var theme = stored || (matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark')
  root.dataset.theme = theme
})()

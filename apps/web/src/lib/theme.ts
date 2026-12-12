import { computed, ref } from 'vue'

export type Theme = 'light' | 'dark'

const STORAGE_KEY = 'theme'

function systemPreference(): Theme {
  return window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark'
}

// Module-level singleton — every component importing this shares one reactive value:
// the visitor's own theme, saved or the OS's, as public/theme-init.js chose it before
// Vue mounted. Read from storage rather than from `data-theme`, which a public page
// forces to light (see enterShowcase).
//
// Guarded for the build-time prerender script (scripts/prerender.mts), which
// renders the layouts — and therefore this module — under Node, with
// no window/document globals.
const theme = ref<Theme>(
  typeof window === 'undefined'
    ? 'dark'
    : ((localStorage.getItem(STORAGE_KEY) as Theme | null) ?? systemPreference()),
)

// The wordmark for the current theme. It's served from public/ rather than
// imported: the prerender renders through vite-node, where an imported asset
// resolves to its dev path (/src/assets/…), which the built site 404s on.
const logo = computed(() =>
  theme.value === 'light' ? '/img/logo-light.svg' : '/img/logo-dark.svg',
)

// How many public pages are mounted. A count, not a flag: on navigation between
// two public pages the next one can mount before the last one unmounts.
let showcases = 0

// Puts the page's theme on <html>: light with the showcase palette while a public
// page is mounted (PRD theme), the visitor's own theme otherwise.
function paint() {
  const root = document.documentElement
  if (showcases > 0) {
    root.dataset.theme = 'light'
    root.dataset.showcase = ''
  } else {
    root.dataset.theme = theme.value
    delete root.dataset.showcase
  }
}

function apply(value: Theme) {
  theme.value = value
  localStorage.setItem(STORAGE_KEY, value)
  paint()
}

// Called by LandingLayout as it mounts and unmounts; neither saves anything.
export function enterShowcase() {
  showcases++
  paint()
}

export function leaveShowcase() {
  showcases--
  paint()
}

export function useTheme() {
  function setTheme(value: Theme) {
    apply(value)
  }

  function toggleTheme() {
    apply(theme.value === 'dark' ? 'light' : 'dark')
  }

  return { theme, logo, setTheme, toggleTheme }
}

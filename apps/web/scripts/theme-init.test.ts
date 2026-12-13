// public/theme-init.js, loaded by index.html, sets the theme before the
// first paint. It's run here as the browser runs it: a classic script
// against the page's globals.
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const webDir = join(dirname(fileURLToPath(import.meta.url)), '..')
const indexHtml = readFileSync(join(webDir, 'index.html'), 'utf-8')
const themeInit = readFileSync(join(webDir, 'public/theme-init.js'), 'utf-8')

function boot(osPrefersLight: boolean) {
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: query === '(prefers-color-scheme: light)' ? osPrefersLight : !osPrefersLight,
  }))
  // eslint-disable-next-line no-new-func -- runs the served script as the browser does
  new Function(themeInit)()
  return document.documentElement.dataset.theme
}

beforeEach(() => {
  localStorage.clear()
  delete document.documentElement.dataset.theme
  delete document.documentElement.dataset.showcase
  history.replaceState(null, '', '/')
})

// A prerendered page as the server sends it: <html> marked with the public
// page it was rendered for, opened at urlPath.
function openPrerendered(renderedFor: string, urlPath: string) {
  document.documentElement.dataset.showcase = renderedFor
  history.replaceState(null, '', urlPath)
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('theme-init.js', () => {
  it('runs as a blocking script in <head>, before the body is painted', () => {
    // Parsed into a <template>, whose content is inert: nothing in it loads
    // or runs, so the page's stylesheets aren't fetched.
    const head = document.createElement('template')
    head.innerHTML = /<head>([\s\S]*)<\/head>/.exec(indexHtml)?.[1] ?? ''
    const script = head.content.querySelector('script[src="/theme-init.js"]')

    expect(script).not.toBeNull()
    for (const attribute of ['async', 'defer', 'type'])
      expect(script!.hasAttribute(attribute)).toBe(false)
  })

  it('paints the sign-up, sign-in and password pages light, whatever the saved theme', () => {
    localStorage.setItem('theme', 'dark')
    for (const path of ['/sign-up', '/sign-in', '/forgot-password', '/reset-password']) {
      history.replaceState(null, '', path)
      expect(boot(false)).toBe('light')
      expect(document.documentElement.dataset.showcase).toBe(path)
      delete document.documentElement.dataset.showcase
    }
    history.replaceState(null, '', '/accept-terms')
    expect(boot(false)).toBe('dark')
  })

  it("gives a returning visitor their saved theme, whatever the OS's preference", () => {
    localStorage.setItem('theme', 'light')
    expect(boot(false)).toBe('light')

    localStorage.setItem('theme', 'dark')
    expect(boot(true)).toBe('dark')
  })

  it("gives a first-time visitor the theme matching the OS's prefers-color-scheme", () => {
    expect(boot(true)).toBe('light')
    expect(boot(false)).toBe('dark')
  })

  it('keeps a public page light before the first paint, whatever was saved or the OS prefers', () => {
    localStorage.setItem('theme', 'dark')
    openPrerendered('/pricing', '/pricing')
    expect(boot(false)).toBe('light')
    expect(document.documentElement.dataset.showcase).toBe('/pricing')
  })

  it('keeps the 404 page light at any path', () => {
    localStorage.setItem('theme', 'dark')
    openPrerendered('*', '/no-such-page')
    expect(boot(false)).toBe('light')
  })

  it('gives an app route their saved theme though the server sends it the prerendered homepage', () => {
    localStorage.setItem('theme', 'dark')
    openPrerendered('/', '/dashboard')
    expect(boot(true)).toBe('dark')
    expect(document.documentElement.hasAttribute('data-showcase')).toBe(false)
  })
})

// Guards the design system (docs/reference/design.md): pages use the type,
// radius, shadow and color tokens, never a literal. A value the scale lacks
// is a change to design.md and style.css first, not an arbitrary class here.
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join, relative } from 'node:path'
import { describe, expect, it } from 'vitest'

const SRC = __dirname

const RULES: { name: string; pattern: RegExp }[] = [
  { name: 'literal font size', pattern: /\btext-\[(?:length:[^\]]+|[0-9.]+(?:px|rem))\]/g },
  { name: 'literal tracking', pattern: /\btracking-\[[^\]]+\]/g },
  { name: 'literal radius', pattern: /\brounded(?:-[a-z]{1,2})?-\[[^\]]+\]/g },
  { name: 'literal shadow', pattern: /\bshadow-\[(?!var\()[^\]]+\]/g },
  { name: 'token without var()', pattern: /\b[a-z]+-\[--[a-z0-9-]+\]/g },
  { name: 'hex color', pattern: /#[0-9a-fA-F]{6}\b|#[0-9a-fA-F]{3}\b(?![\w-])/g },
]

// The two sizes outside the scale (design.md §3): the 404 numeral, and the
// sandbox's crontab line, which scales with its panel to stay on one line.
const ALLOWED = new Set([
  'components/NotFoundHero.vue: literal tracking: tracking-[-0.06em]',
  'components/PingSimulator.vue: literal font size: text-[length:clamp(10px,2.3cqi,13px)]',
])

function sourceFiles(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name)
    if (statSync(path).isDirectory()) return sourceFiles(path)
    return /\.(vue|ts)$/.test(name) && !name.endsWith('.test.ts') ? [path] : []
  })
}

// Only the template and class strings matter: drop comments and
// <style>/<script> blocks' URLs so a "#fff" in prose or an anchor like
// "#pricing" isn't read as a color.
// Removes every match, again until none is left, so a comment nested in
// another's leftovers ("<!-<!-- -->-") goes too.
function stripAll(text: string, pattern: RegExp): string {
  let previous: string
  do {
    previous = text
    text = text.replace(pattern, '')
  } while (text !== previous)
  return text
}

function classText(source: string): string {
  return stripAll(stripAll(source, /<!--[\s\S]*?-->/g), /\/\*[\s\S]*?\*\//g)
    .replace(/^\s*\/\/.*$/gm, '')
    .replace(/(href|to|id)="#?[^"]*"/g, '')
    .replace(/['"`]#[a-z][\w-]*['"`]/g, '')
}

describe('design tokens', () => {
  it('uses no literal size, tracking, radius, shadow or color in a page', () => {
    const found: string[] = []
    for (const file of sourceFiles(SRC)) {
      const rel = relative(SRC, file)
      const text = classText(readFileSync(file, 'utf8'))
      for (const { name, pattern } of RULES) {
        for (const match of text.matchAll(pattern)) {
          const entry = `${rel}: ${name}: ${match[0]}`
          if (!ALLOWED.has(entry)) found.push(entry)
        }
      }
    }
    expect(found).toEqual([])
  })
})

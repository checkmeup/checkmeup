import { describe, expect, it } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { routes } from '@/router/routes'
import { articlesMeta, getPost, postsMeta } from '@/blog/posts'
import { inlineSegments } from '@/lib/inlineLinks'
import type { ContentBlock } from '@/blog/types'

// The links written into posts' text, `[anchor](/path)` (lib/inlineLinks.ts):
// BlogPostView makes them links only in paragraphs and list items, so
// anywhere else the markup would show as it is; and a site path has to be a
// page, not the catch-all 404.
const router = createRouter({ history: createMemoryHistory(), routes })
const slugs = new Set(postsMeta.map((m) => m.slug))

function linkedTexts(block: ContentBlock): string[] {
  if (block.type === 'p') return [block.text]
  if (block.type === 'ul') return block.items
  return []
}

function otherTexts(block: ContentBlock): string[] {
  if (block.type === 'p' || block.type === 'ul' || block.type === 'code') return []
  if (block.type === 'table') return [...block.headers, ...block.rows.flat()]
  return Object.values(block).filter((v): v is string => typeof v === 'string')
}

const links = (text: string) => inlineSegments(text).filter((s) => 'to' in s)

describe('links in blog posts', () => {
  it('puts links only in paragraphs and list items', async () => {
    for (const meta of postsMeta) {
      const post = await getPost(meta.slug)
      for (const block of post!.content) {
        for (const text of otherTexts(block)) expect(links(text), `${meta.slug}: ${text}`).toEqual([])
      }
    }
  })

  it('links only to pages that exist', async () => {
    for (const meta of postsMeta) {
      const post = await getPost(meta.slug)
      for (const block of post!.content) {
        for (const link of linkedTexts(block).flatMap(links)) {
          if (!('to' in link) || link.external) continue
          const path = link.to.split('#')[0]
          const blogSlug = /^\/blog\/(.+)$/.exec(path)?.[1]
          if (blogSlug) {
            expect(slugs.has(blogSlug), `${meta.slug} → ${link.to}`).toBe(true)
            continue
          }
          const resolved = router.resolve(path)
          expect(resolved.name, `${meta.slug} → ${link.to}`).not.toBe('not-found')
          expect(resolved.matched[0]?.path, `${meta.slug} → ${link.to}`).not.toBe('/:pathMatch(.*)*')
        }
      }
    }
  })

  it('gives every monitoring article at least two links in its text', async () => {
    const building = new Set(['building'])
    for (const meta of articlesMeta.filter((m) => !building.has(m.topic ?? ''))) {
      const post = await getPost(meta.slug)
      const count = post!.content.flatMap(linkedTexts).flatMap(links).length
      expect(count, meta.slug).toBeGreaterThanOrEqual(2)
    }
  })
})

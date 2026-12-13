import { describe, expect, it } from 'vitest'
import { relatedPosts } from './relatedPosts'
import type { BlogPostMeta, BlogTopic } from '@/blog/types'

const post = (slug: string, topic: BlogTopic): BlogPostMeta => ({
  slug,
  topic,
  kind: 'article',
  title: slug,
  date: 'July 1, 2026',
  readTime: '5 min read',
  excerpt: '',
})

// Oldest first, as articlesMeta keeps them.
const articles = [
  post('mvp', 'building'),
  post('cron-guide', 'cron'),
  post('ssl-story', 'ssl'),
  post('uptime-guide', 'uptime'),
  post('gha', 'cron'),
  post('mcp', 'cron'),
]

describe('relatedPosts', () => {
  it('puts posts on the same topic first, newest first, and leaves the post itself out', () => {
    expect(relatedPosts(articles[4], articles).map((p) => p.slug)).toEqual([
      'mcp',
      'cron-guide',
      'uptime-guide',
    ])
  })

  it('fills up with the newest other posts, building notes last', () => {
    expect(relatedPosts(articles[2], articles, 5).map((p) => p.slug)).toEqual([
      'mcp',
      'gha',
      'uptime-guide',
      'cron-guide',
      'mvp',
    ])
  })

  it('returns fewer when there are not enough other posts', () => {
    expect(relatedPosts(articles[0], articles.slice(0, 2))).toHaveLength(1)
  })
})

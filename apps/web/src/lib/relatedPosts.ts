import type { BlogPostMeta } from '@/blog/types'

// The articles under a post's "Read next": those on its topic first, then the
// rest, newest first within each, building notes last (a reader who came for
// a monitoring guide wants another guide before the story of the build).
// `articles` is oldest first, as articlesMeta keeps them.
export function relatedPosts<T extends BlogPostMeta>(
  current: BlogPostMeta,
  articles: readonly T[],
  count = 3,
): T[] {
  const rank = (post: T) => {
    if (current.topic && post.topic === current.topic) return 0
    return post.topic === 'building' ? 2 : 1
  }
  return articles
    .map((post, index) => ({ post, index }))
    .filter(({ post }) => post.slug !== current.slug)
    .sort((a, b) => rank(a.post) - rank(b.post) || b.index - a.index)
    .slice(0, count)
    .map(({ post }) => post)
}

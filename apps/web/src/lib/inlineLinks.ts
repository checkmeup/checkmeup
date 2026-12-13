// A link inside a blog paragraph or list item, written as Markdown's
// `[anchor](/path)`: only a site path (starting with `/`) or an http(s) URL
// counts, so text that merely looks like it, such as a Markdown badge's
// `![status](...)` quoted in a release note, stays text.
export type InlineSegment = { text: string } | { text: string; to: string; external: boolean }

const LINK = /\[([^\]]+)\]\((\/[^)\s]*|https?:\/\/[^)\s]+)\)/g

export function inlineSegments(text: string): InlineSegment[] {
  const segments: InlineSegment[] = []
  let last = 0
  for (const match of text.matchAll(LINK)) {
    const [whole, anchor, to] = match
    if (match.index > last) segments.push({ text: text.slice(last, match.index) })
    segments.push({ text: anchor, to, external: !to.startsWith('/') })
    last = match.index + whole.length
  }
  if (last < text.length || segments.length === 0) segments.push({ text: text.slice(last) })
  return segments
}


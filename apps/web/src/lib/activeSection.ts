// Which section of a long page is being read, for the sidebar that marks it
// (SectionNav): the last one whose top has reached `band`, the line under the
// sticky header; the first before any has; the last once the page is scrolled
// to its end, where a short closing section can't reach the line.
export function activeSectionIndex(tops: number[], band: number, atEnd: boolean): number {
  if (tops.length === 0) return -1
  if (atEnd) return tops.length - 1
  let index = 0
  for (let i = 0; i < tops.length; i++) {
    if (tops[i] > band) break
    index = i
  }
  return index
}

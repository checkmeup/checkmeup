import { describe, expect, it } from 'vitest'
import { inlineSegments } from './inlineLinks'

describe('inlineSegments', () => {
  it('leaves text without links as one segment', () => {
    expect(inlineSegments('No links here.')).toEqual([{ text: 'No links here.' }])
  })

  it('splits a site link out of the text around it', () => {
    expect(inlineSegments('See [the docs](/docs#mcp) first.')).toEqual([
      { text: 'See ' },
      { text: 'the docs', to: '/docs#mcp', external: false },
      { text: ' first.' },
    ])
  })

  it('marks an http(s) URL external', () => {
    expect(inlineSegments('[IANA](https://data.iana.org/rdap/dns.json)')).toEqual([
      { text: 'IANA', to: 'https://data.iana.org/rdap/dns.json', external: true },
    ])
  })

  it('reads several links in one text', () => {
    const links = inlineSegments('[a](/a) and [b](/b)').filter((s) => 'to' in s)
    expect(links.map((s) => s.text)).toEqual(['a', 'b'])
  })

  it('keeps bracket text that is no link as it is', () => {
    const text = 'Markdown embed (`![status](...)`), and [draft] notes.'
    expect(inlineSegments(text)).toEqual([{ text }])
  })

  it('returns one empty segment for empty text', () => {
    expect(inlineSegments('')).toEqual([{ text: '' }])
  })
})

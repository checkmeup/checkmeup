const MONTHS = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
]

// A post's date as postsMeta writes it, "December 12, 2026", as the ISO date
// "2026-12-12" for its JSON-LD. Read by hand, not by `new Date()`, which
// takes such a string as local midnight: east of UTC that is the day before
// in ISO, so the browser's tag disagreed with the prerendered one. Null for a
// date in any other shape.
export function isoPostDate(date: string): string | null {
  const match = /^([A-Z][a-z]+) (\d{1,2}), (\d{4})$/.exec(date.trim())
  if (!match) return null
  const month = MONTHS.indexOf(match[1]) + 1
  const day = Number(match[2])
  if (month === 0 || day < 1 || day > 31) return null
  return `${match[3]}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`
}

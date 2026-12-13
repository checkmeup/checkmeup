// Checkmeup's platform-wide totals (GET /api/v1/stats).
export interface PlatformStats {
  monitors: number
  pings30d: number
  checks30d: number
  incidents30d: number
}

// Below these a number undersells the service more than it proves it, so
// it's left out rather than shown small. For a monitoring service a count
// reads against a check a minute per site: 59,884 checks in 30 days came to
// about one a minute for all of Checkmeup and looked like no one used it.
const thresholds = {
  checks30d: 1_000_000,
  pings30d: 100_000,
  incidents30d: 1_000,
  monitors: 1_000,
}

// The line under checkmeup.net's live strip, between its date labels: only the totals big enough to show,
// or null when none are and the line should stay empty.
export function statsLine(stats: PlatformStats): string | null {
  const fmt = (n: number) => n.toLocaleString('en-US')
  const parts: string[] = []
  if (stats.checks30d >= thresholds.checks30d) parts.push(`${fmt(stats.checks30d)} checks`)
  if (stats.pings30d >= thresholds.pings30d) parts.push(`${fmt(stats.pings30d)} cron pings`)
  if (stats.incidents30d >= thresholds.incidents30d)
    parts.push(`${fmt(stats.incidents30d)} outages caught`)
  if (parts.length === 0) return null
  const line = `${parts.join(' · ')} across Checkmeup in the last 30 days`
  return stats.monitors >= thresholds.monitors
    ? `${line} · ${fmt(stats.monitors)} monitors running now`
    : line
}

// The days before expiry an SSL or domain monitor warns at, and how its days
// left read: both follow the thresholds the monitor picked rather than a
// fixed 30 days (PRD expiry-thresholds). The presets are the ones the API
// accepts (apps/api/internal/handler/expiry_thresholds.go).

export const EXPIRY_THRESHOLD_PRESETS: number[][] = [
  [30, 14, 7],
  [14, 7, 3],
  [7, 3, 1],
]

export const DEFAULT_SSL_EXPIRY_THRESHOLDS = [14, 7, 3]
export const DEFAULT_DOMAIN_EXPIRY_THRESHOLDS = [30, 14, 7]

/** A preset as the form's select shows it, "(default)" after the type's default. */
export function thresholdsLabel(preset: number[], byDefault: number[]): string {
  const [a, b, c] = preset
  const text = `${a}, ${b} and ${c} ${c === 1 ? 'day' : 'days'} before`
  return preset.join() === byDefault.join() ? `${text} (default)` : text
}

/**
 * The color of a monitor's days left: amber while expiring soon (past its
 * first threshold), red once expired or a check fails with the expiry
 * passed, undefined otherwise.
 */
export function daysLeftColor(status: string, days: number): string | undefined {
  if (status === 'expired' || days < 0) return 'var(--status-down)'
  if (status === 'expiring_soon') return 'var(--status-degraded)'
  return undefined
}

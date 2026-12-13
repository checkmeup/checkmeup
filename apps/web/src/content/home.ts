// The status page mockup: the kind of monitors a freelancer puts on a
// client's page.
export const statusRows = [
  { name: 'acme-shop.com', pct: '100%' },
  { name: 'api.client.io', pct: '98%' },
  { name: 'backup: nightly', pct: '99%' },
]

export interface PricingPlan {
  name: string
  price: number
  description: string
  highlight: boolean
  cta: string
}

export const plans: PricingPlan[] = [
  {
    name: 'Hobby',
    price: 0,
    description: 'Your own side projects',
    highlight: false,
    cta: 'Start free',
  },
  {
    name: 'Solo',
    price: 9,
    description: 'A freelancer with a few clients',
    highlight: false,
    cta: 'Start Solo',
  },
  {
    name: 'Startup',
    price: 29,
    description: 'A small agency',
    highlight: true,
    cta: 'Start Startup',
  },
  {
    name: 'Enterprise',
    price: 99,
    description: 'An agency with a page per client',
    highlight: false,
    cta: 'Start Enterprise',
  },
]

// The landing page's plan comparison: only what differs between plans, one
// value per plan in `plans` order. Values match PricingView's featureRows —
// keep the two in sync.
export const planRows = [
  { label: 'Monitors', values: ['10', '30', '100', '1000'] },
  { label: 'Fastest check', values: ['5 min', '1 min', '1 min', '1 min'] },
  { label: 'Status pages', values: ['1', '3', '10', '100'] },
  { label: 'White-label status pages', values: ['—', '✓', '✓', '✓'] },
  { label: 'Notification channels', values: ['5', '20', '50', '100'] },
  { label: 'SMS credits / month', values: ['—', '10', '30', '100'] },
]

// What every plan gets, so the comparison above doesn't repeat it per column.
export const everyPlan =
  'Every plan: all six monitor types, projects, execution logs, incidents, maintenance windows, and Telegram, email, Slack and webhook alerts.'

// The monitor types, as the landing page's cards and the monitor type pages
// show them. Intervals and thresholds match DocsView — keep the two in sync.
// `id` is the card's anchor, which the hero's eyebrow links to. `summary` is
// the card's two lines, `badge` how often it looks, in the card's corner:
// mono only when it's a value (`1 min`), not a phrase. The type pages show
// `watches`, `often` and `alerts` in full.
export const monitorTypes = [
  {
    id: 'cron',
    summary: 'Your job pings us when it ends. We alert if the ping is late or a run never finishes.',
    badge: { text: 'Schedule + grace', mono: false },
    name: 'Cron job monitoring',
    watches: 'A ping your job sends when it finishes',
    often: 'Your schedule + grace window',
    oftenNote: 'e.g. alert if a 5-min job hangs',
    alerts: 'A ping is later than the grace period you chose, or a started run never finishes',
  },
  {
    id: 'uptime',
    summary: "Checks a URL's status, a keyword or JSON. Alerts on errors and slow responses.",
    badge: { text: '1 min', mono: true },
    name: 'Uptime monitoring',
    watches: 'A URL: its status code, a keyword, or JSON fields',
    often: '1 min',
    oftenNote: '5 min on Hobby',
    alerts: 'The response is an error, too slow, or missing what you expect',
  },
  {
    id: 'ssl',
    summary: "Reads the certificate on port 443. Warns 14, 7 and 3 days out, or once it's invalid.",
    badge: { text: 'daily', mono: true },
    name: 'SSL expiry monitoring',
    watches: 'The certificate on port 443',
    often: 'daily',
    oftenNote: null,
    alerts: 'It expires in 14, 7 or 3 days (or the days you pick), or is already invalid',
  },
  {
    id: 'domain',
    summary: "Watches the domain's registration. Warns 30, 14 and 7 days before it expires.",
    badge: { text: 'daily', mono: true },
    name: 'Domain expiry monitoring',
    watches: "The domain's registration",
    often: 'daily',
    oftenNote: null,
    alerts: 'It expires in 30, 14 or 7 days (or the days you pick), or already has',
  },
  {
    id: 'port',
    summary: 'Connects to host:port. Alerts when it stops answering, or a closed one opens.',
    badge: { text: '1 min', mono: true },
    name: 'Port (TCP) monitoring',
    watches: 'A raw TCP connect to host:port',
    often: '1 min',
    oftenNote: '5 min on Hobby',
    alerts: 'The port stops answering — or, for one that should stay closed, starts',
  },
  {
    id: 'dns',
    summary: 'Watches A, AAAA, CNAME, MX, TXT or NS. Alerts if it changes or stops resolving.',
    badge: { text: '1 min', mono: true },
    name: 'DNS record monitoring',
    watches: 'An A, AAAA, CNAME, MX, TXT or NS record',
    often: '1 min',
    oftenNote: '5 min on Hobby',
    alerts: 'The record changes or stops resolving',
  },
]

// What people use Checkmeup for, as the landing page shows it before the
// pricing.
export const useCases = [
  {
    title: 'Nightly backups & workers',
    body: 'Catch silent failures when pg_dump, queue workers, or billing syncs stall at 3 AM.',
  },
  {
    title: 'Client retainer sites',
    body: 'Give clients a branded status page so they check uptime there before pinging you.',
  },
  {
    title: 'Preventable expirations',
    body: 'Get warned 14 days before an SSL cert or client domain expires and takes checkout down.',
  },
]

// What a missed ping actually sends, as the landing page shows it under the
// spec table. The text mirrors buildOverdueAlert and buildAlert in
// apps/api/internal/worker — keep them in sync. The expected time already
// includes the grace period, so a 03:00 job with 5 minutes' grace is
// expected at 03:05.
export const sampleTelegram = {
  name: 'nightly-backup',
  headline: 'missed its ping',
  time: '03:05',
  details: [
    { label: 'Schedule', value: '0 3 * * *', code: true },
    { label: 'Expected at', value: '03:05:00 UTC', code: false },
    { label: 'Missed by', value: '18s', code: false },
  ],
}

export const sampleWebhook = {
  requestLine: 'POST /hooks/checkmeup HTTP/1.1',
  headers: [
    { name: 'Content-Type', value: 'application/json' },
    { name: 'X-Checkmeup-Signature', value: '7c1e9a…f03b' },
  ],
  body: {
    eventType: 'down',
    monitorName: 'nightly-backup',
    monitorType: 'cron',
    reason: 'missed its ping — expected at 03:05:00 UTC, missed by 18s',
    timestamp: '2026-10-15T03:05:18Z',
  },
}

// The same miss as Slack and email carry it: slack.DownMessage in
// apps/api/internal/slack and buildAlert's email in apps/api/internal/worker
// — keep them in sync.
export const sampleSlack = {
  header: '🔴 nightly-backup is down',
  fields: [
    { label: 'Monitor', value: 'nightly-backup' },
    { label: 'Type', value: 'cron' },
    { label: 'Reason', value: sampleWebhook.body.reason },
  ],
}

export const sampleEmail = {
  subject: 'DOWN: nightly-backup missed its ping',
  headline: '🔴 nightly-backup missed its ping',
  details: ['Schedule: 0 3 * * *', 'Expected at: 03:05:00 UTC', 'Missed by: 18s'],
}

// The same miss as an SMS: buildOverdueAlert's SMS line in
// apps/api/internal/worker/worker_cron.go, prefixed by buildAlert — keep them
// in sync.
export const sampleSms =
  'Checkmeup: nightly-backup is DOWN (missed its ping - expected at 03:05:00 UTC, missed by 18s)'

// The production status page of checkmeup.net itself; the landing hero shows
// its live 90-day strip.
export const ownStatusSlug = 'checkmeup-net'
// Its title, shown before the page's summary (which carries the title too)
// has loaded.
export const ownStatusTitle = 'checkmeup.net'

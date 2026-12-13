// The status page mockup: the kind of monitors a freelancer puts on a
// client's page, each with its uptime and the days of its 40-day strip that
// had an outage. Uptime counts checks, a day turns red for any outage in it,
// so a short one leaves 99.86% and a red day.
export const statusRows: { name: string; pct: string; down: number[]; incident?: string }[] = [
  { name: 'acme-shop.com', pct: '99.98%', down: [] },
  { name: 'api.client.io', pct: '99.86%', down: [19], incident: 'API down for 12 minutes · 3 weeks ago' },
  { name: 'backup: nightly', pct: '100%', down: [] },
]

// What a client sees on a status page, beside the mockup: each one a real
// feature (ADR status-pages, ADR billing). The live badge, the last item, is
// drawn in the page itself, with the badge beside it.
export const statusPageFeatures = [
  'Incidents, with an update each time you post one',
  'Planned maintenance shown as maintenance, not an outage',
  'No "Powered by Checkmeup" on paid plans',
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
    cta: 'Choose Solo',
  },
  {
    name: 'Startup',
    price: 29,
    description: 'A small agency',
    highlight: true,
    cta: 'Choose Startup',
  },
  {
    name: 'Enterprise',
    price: 99,
    description: 'An agency with a page per client',
    highlight: false,
    cta: 'Choose Enterprise',
  },
]

// The landing page's plan comparison: only what differs between plans, one
// value per plan in `plans` order. Values match PricingView's featureRows —
// keep the two in sync.
export const planRows = [
  { label: 'Monitors', values: ['10', '30', '100', '1,000'] },
  { label: 'Fastest check', values: ['5 min', '1 min', '1 min', '1 min'] },
  { label: 'Status pages', values: ['1', '3', '10', '100'] },
  { label: 'Status pages without our branding', values: ['—', '✓', '✓', '✓'] },
  { label: 'Notification channels', values: ['5', '20', '50', '100'] },
  { label: 'SMS credits / month', values: ['—', '10', '30', '100'] },
]

// What every plan gets, so the comparison above doesn't repeat it per column.
export const everyPlan =
  'Every plan: all six monitor types, projects, execution logs, incidents, maintenance windows, and Telegram, email, Slack and webhook alerts.'

// The three reasons a freelancer would leave UptimeRobot for Checkmeup, under
// the pricing table: the `reasons` of its page in content/alternatives.ts,
// checked on that page's `asOf`. Keep the two in sync; copied rather than
// imported, so the homepage doesn't pull in every comparison.
export const vsUptimeRobot = [
  'Cron jobs, certificates and domains watched on the free plan, next to your sites.',
  'Webhook, Telegram and Slack alerts on every plan, not from $41 a month.',
  'Status pages without our branding from $9 a month, for pages you give clients.',
]

// The MCP server, as the home page's editor section says it (DocsMcp holds
// the setup). Each point is something the server really does (mcp.go).
export const mcpPoints = [
  'Cursor, Claude Code and any MCP client, with an API key from Settings.',
  'Monitors made this way get the same checks, limits and alert channels as the app.',
  'A read-only key answers "is anything down?" and can change nothing.',
]

// The monitor types, as the landing page's cards and the monitor type pages
// show them. Intervals and thresholds match DocsView — keep the two in sync.
// `id` is the card's anchor, which the hero's eyebrow links to. `summary` is
// the card's two lines, `badge` how often it looks, in the card's corner:
// mono only when it's a value (`1 min`), not a phrase, and `tool` the free
// checker its card links to, where there is one. The type pages show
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
    tool: { to: '/tools/cron-expression', label: 'Try the free cron explainer' },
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
    tool: null,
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
    tool: { to: '/tools/ssl-checker', label: 'Try the free SSL checker' },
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
    tool: { to: '/tools/domain-expiry-checker', label: 'Try the free domain checker' },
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
    tool: null,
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
    tool: { to: '/tools/dns-lookup', label: 'Try the free DNS lookup' },
  },
]

// What a website going down actually sends, as the landing page shows it
// under the monitor cards: the hero sandbox's acme-shop.com, its check failed
// at 14:32 and again on the recheck 30 seconds later. The text mirrors
// buildUptimeDownAlert and buildAlert in apps/api/internal/worker — keep
// them in sync.
export const sampleTelegram = {
  name: 'acme-shop.com',
  headline: 'is down',
  time: '14:32',
  details: [
    { label: 'URL', value: 'https://acme-shop.com', code: true },
    { label: 'Reason', value: 'HTTP 503', code: false },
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
    monitorName: 'acme-shop.com',
    monitorType: 'uptime',
    reason: 'HTTP 503',
    timestamp: '2026-10-15T14:32:30Z',
  },
}

// The same outage as Slack and email carry it: slack.DownMessage in
// apps/api/internal/slack and buildAlert's email in apps/api/internal/worker
// — keep them in sync.
export const sampleSlack = {
  header: '🔴 acme-shop.com is down',
  fields: [
    { label: 'Monitor', value: 'acme-shop.com' },
    { label: 'Type', value: 'uptime' },
    { label: 'Reason', value: sampleWebhook.body.reason },
  ],
}

export const sampleEmail = {
  subject: 'DOWN: acme-shop.com',
  headline: '🔴 acme-shop.com is down',
  details: ['URL: https://acme-shop.com', 'Reason: HTTP 503'],
}

// The same outage as an SMS: buildUptimeDownAlert's SMS line in
// apps/api/internal/worker/worker_uptime.go, prefixed by buildAlert — keep
// them in sync.
export const sampleSms = 'Checkmeup: acme-shop.com is DOWN (HTTP 503)'

// The production status page of checkmeup.net itself; the landing hero shows
// its live 90-day strip.
export const ownStatusSlug = 'checkmeup-net'
// Its title, shown before the page's summary (which carries the title too)
// has loaded.
export const ownStatusTitle = 'checkmeup.net'

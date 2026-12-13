export interface FaqEntry {
  q: string
  a: string
}

export interface FaqCategory {
  id: string
  label: string
  entries: FaqEntry[]
}

export const faqCategories: FaqCategory[] = [
  {
    id: 'getting-started',
    label: 'Getting started',
    entries: [
      {
        q: 'How do I create my first monitor?',
        a: "Sign up, pick a monitor type from the dashboard, and fill in the form. There's no setup wizard — the whole thing takes under a minute.",
      },
      {
        q: 'What can I monitor?',
        a: "Six things: scheduled jobs that should run on a cadence (cron monitors), URLs that should always respond (uptime monitors), TLS certificates that shouldn't be allowed to quietly expire (SSL monitors), domain registrations that shouldn't be allowed to lapse (domain monitors), raw host:port connectivity for anything that isn't HTTP — mail servers, databases, custom daemons (port monitors), and DNS records that shouldn't change unexpectedly (DNS monitors).",
      },
      {
        q: 'Do I need to install anything?',
        a: 'No. Cron monitors work by calling a ping URL at the end of your job (a single curl line). Uptime, SSL, domain, port, and DNS monitors just need a URL, hostname, domain, host:port, or DNS record — nothing runs on your servers.',
      },
    ],
  },
  {
    id: 'billing',
    label: 'Billing & plans',
    entries: [
      {
        q: 'Do I need a credit card to start?',
        a: 'No. The Hobby plan is free forever with no credit card required.',
      },
      {
        q: 'What counts as a "monitor"?',
        a: 'Each cron job, uptime URL, SSL certificate, domain, port, or DNS record you track counts as one monitor. The limit applies to the total across all types.',
      },
      {
        q: 'Can I change plans later?',
        a: 'Yes — upgrade or downgrade at any time. Billing adjusts automatically on your next cycle.',
      },
      {
        q: 'Can I pay annually instead of monthly?',
        a: 'Yes — every paid plan offers an annual option at two months free versus paying monthly. Toggle it in Settings → Billing, or when picking a plan on the pricing page.',
      },
      {
        q: 'What happens if I exceed my monitor limit?',
        a: "You'll see an error when creating a new monitor and can choose to upgrade. Existing monitors keep running — we never pause them mid-cycle.",
      },
      {
        q: 'Which payment methods do you accept?',
        a: 'All major credit and debit cards via Paddle, which handles global tax compliance so you pay the right tax wherever you are.',
      },
      {
        q: 'Is there a refund policy?',
        a: "Yes. Contact us within 30 days of any charge and we'll issue a full refund, no questions asked.",
      },
    ],
  },
  {
    id: 'monitors',
    label: 'Monitors & alerts',
    entries: [
      {
        q: 'How do alerts work?',
        a: "Add notification channels in Settings — Telegram, email, Slack, webhook, or SMS (paid plans) — then assign them to each monitor. Alerts are capped at 3 per incident by default (configurable per monitor) so a flapping check doesn't spam you; a single alert event counts as one toward the cap regardless of how many channels it fires on. The recovery alert always sends regardless of the cap.",
      },
      {
        q: "What's the minimum check interval?",
        a: "5 minutes for uptime, port, and DNS monitors on Hobby, 1 minute on paid plans. SSL certificates and domains are both checked once a day. Cron monitors alert based on your job's own schedule plus a grace period you choose.",
      },
      {
        q: 'Can a port monitor alert me if a port becomes reachable, not just unreachable?',
        a: 'Yes — set its expected state to "closed" instead of the default "open". That flips the check into a security monitor: it alerts if a port that should be firewalled off (a database bound to a public interface, an admin panel, a debug port) unexpectedly starts accepting connections, rather than alerting when a service goes down.',
      },
      {
        q: 'Can I check the response body, not just the status code?',
        a: "Yes — every uptime monitor, on every plan including Hobby, supports an optional keyword check: require text to be present, or fail if it is. Useful for catching a maintenance page served with a 200 or an error embedded in a JSON response. We search the first 512 KB of the body; it's never stored, only the pass/fail reason.",
      },
      {
        q: 'Can I assert on specific fields in a JSON response, or fail on a slow response?',
        a: "Yes — uptime monitors support JSON field assertions (e.g. $.status equals ok, with equals/not equals/contains/greater-than/less-than comparators), and the request timeout (1-30 seconds, 10 by default) doubles as your slow-response cutoff: a response that doesn't arrive in time counts as down. All configured checks — accepted status codes, keyword, JSON assertions — must pass for the monitor to be considered up.",
      },
      {
        q: 'Can I group monitors by client?',
        a: "Yes — with projects. Put each monitor in a project (one per client is typical) from the Projects page or the monitor's form. The Monitors page then shows each project as its own section with what needs attention, and every alert for a project's monitor starts with its name, like \"[Acme] nightly-backup missed its ping\", on every channel. Projects don't count against your plan.",
      },
      {
        q: 'Which domains can a domain monitor check?',
        a: "Most of them. Registration data comes over RDAP, which covers .com, .net, .org and most other TLDs; for .il, .io, .co, .me, .us, .it, .ru, .jp, .cn and .se, whose registries don't run RDAP, it's read from WHOIS instead. Domains under .de, .eu and .at can't be monitored because those registries don't publish expiry dates, and .ch, .li and .es only answer WHOIS for allow-listed clients.",
      },
      {
        q: 'Can I mute alerts for a noisy monitor?',
        a: 'Yes — each monitor has its own alert toggle. Muted monitors keep tracking status and history; only notifications are suppressed.',
      },
      {
        q: 'Can I pause checks during planned maintenance?',
        a: "Yes — schedule a maintenance window covering any combination of monitors. While it's active, those monitors aren't checked at all: no alerts, no incidents, and uptime stats stay untouched. Up to 100 maintenance windows per org, on every plan.",
      },
      {
        q: "Can I read a monitor's status programmatically?",
        a: 'Yes — generate an API key in Settings and call GET /api/v1/public/monitors/{type}/{id}/status with an X-API-Key header, or use the MCP server from an AI assistant. Keys are read-only unless you make one read-write, which lets the MCP server create monitors, and rate-limited to 60 requests/minute. Up to 100 active keys per org, on every plan.',
      },
    ],
  },
  {
    id: 'status-pages',
    label: 'Status pages',
    entries: [
      {
        q: 'Do visitors need an account to view my status page?',
        a: 'No. Status pages are public at checkmeup.net/status/your-slug — no login required, nothing for visitors to install.',
      },
      {
        q: 'Can I use a custom domain or subdomain?',
        a: "Not yet — status pages live at checkmeup.net/status/your-page (a path, not a subdomain), so there's no DNS to configure before sharing a link.",
      },
      {
        q: 'What do visitors see during planned maintenance?',
        a: 'Covered monitors show "Under maintenance" with your optional message, instead of up/down — and it doesn\'t trigger the page\'s outage banner.',
      },
      {
        q: 'Can I embed my status on my own site or README?',
        a: "Yes — every status page has embeddable SVG status badges: one for the page's overall status, plus one per monitor on it. Copy the Markdown or HTML snippet from the status page's detail view.",
      },
      {
        q: 'Can I narrate an outage or degradation myself, not just rely on monitor up/down?',
        a: "Yes — declare an incident from the Incidents page with a title, message, severity, and affected monitors, then post progress updates as status moves from Investigating to Resolved. It shows above the monitor list on the public page and never changes a monitor's own up/down state or triggers alerts.",
      },
      {
        q: 'Can I remove the "Powered by Checkmeup" branding from my status page?',
        a: 'Yes, on Solo and above — each status page has a hide branding toggle in its edit settings that removes the "Powered by Checkmeup" line and FAQ/Terms/Privacy links from the public footer. It\'s set per page, not account-wide.',
      },
      {
        q: 'How long do resolved incidents stay visible?',
        a: '90 days, the same window as check history, on every plan — no difference between Hobby and paid. A still-active incident is never removed on a timer, however old it gets; only resolved ones age out.',
      },
      {
        q: 'Is there a limit on how many incidents I can have?',
        a: "Up to 100 unresolved incidents at once, and up to 100 updates on any single incident, on every plan — resolve an incident or start a new one to free up room. Both are flat safety caps, not a plan allowance, so there's nothing to upgrade past them.",
      },
    ],
  },
  {
    id: 'privacy',
    label: 'Privacy & security',
    entries: [
      {
        q: 'How is my password stored?',
        a: 'As a bcrypt hash — never in plain text. See the full Privacy Policy for what else we collect and why.',
      },
      {
        q: 'Where is my data hosted?',
        a: 'Application hosting and the database run on Hetzner in Germany, within the EU.',
      },
      {
        q: 'Can I delete my account?',
        a: "Yes — email us and we'll delete your account, monitors, check history, and status pages. There's no self-service delete button yet.",
      },
    ],
  },
]

export function findFaqCategory(id: string): FaqCategory | undefined {
  return faqCategories.find((c) => c.id === id)
}

import type { ContentBlock } from '../types'

export const content: ContentBlock[] = [
  {
    type: 'p',
    text: "The moment you know a job needs monitoring is the moment you write it: you're in the editor, the cron line is right there, and setting up a monitor means opening another tab, signing in and filling in a form. Often it doesn't happen, and the job runs unwatched until the day it quietly stops. This release lets the assistant in your editor do it for you.",
  },
  {
    type: 'h2',
    text: 'An MCP server for your monitors',
  },
  {
    type: 'p',
    text: 'Checkmeup now has an MCP server at https://checkmeup.net/api/v1/mcp. Cursor, Claude Code and other MCP clients connect to it with an API key, and then you can ask in plain words: "add a cron monitor for this backup job and put the ping in the script", "watch the certificate and domain for client.com", "is anything down?". It has six tools:',
  },
  {
    type: 'ul',
    items: [
      'list_monitors: every monitor of the org, of all six types, with its status and Project',
      "get_monitor: one monitor's status, the same as the public API returns it",
      'create_cron_monitor: returns the ping URL and the start URL, so the assistant can add the curl line to the job itself',
      'create_uptime_monitor, create_ssl_monitor and create_domain_monitor: give them a URL, a hostname or a domain, and optionally a Project by name',
    ],
  },
  {
    type: 'p',
    text: 'In Claude Code it is one command:',
  },
  {
    type: 'code',
    lang: 'bash',
    text: 'claude mcp add --transport http checkmeup https://checkmeup.net/api/v1/mcp --header "X-API-Key: cmu_live_..."',
  },
  {
    type: 'p',
    text: "The Cursor config is in the docs, under \"MCP server\". A monitor made this way goes through exactly the checks the app runs: the same validation and error messages, your plan's monitor limit and minimum interval, and your default notification channels. I moved those checks out of the app's handlers into functions both call, rather than copying them, so the two can't drift apart.",
  },
  {
    type: 'h2',
    text: 'Read-only and read-write keys',
  },
  {
    type: 'p',
    text: 'Until now an API key could only read, so it never needed a scope. Now that a key can create monitors, each key is read-only or read-write, picked when you create it, and read-only unless you pick otherwise. Any key can list and read monitors; only a read-write key can create one.',
  },
  {
    type: 'p',
    text: "Every key made before this release became read-only. You made those keys when reading was all a key could do, and some of them sit in scripts and CI that I know nothing about; a key that can suddenly create monitors in your account isn't something I wanted to hand out without asking. To create monitors from your editor, make a new read-write key in Settings → API keys.",
  },
  {
    type: 'h2',
    text: "What it doesn't do",
  },
  {
    type: 'p',
    text: "The tools create and read; they don't edit, pause or delete. Changing or removing a monitor is where a misunderstood prompt does real damage, and I'd rather see how people use creating first. Port and DNS monitors can be listed and read but not created yet, since nobody sets those up from an editor as often.",
  },
  {
    type: 'p',
    text: "It also doesn't work as a claude.ai or ChatGPT connector. Those sign in with OAuth, and Checkmeup keeps browser sessions and API keys strictly apart: a session is a cookie, a key is the X-API-Key header, and nothing authenticates with the Authorization header. Adding OAuth would blur that line for a channel nobody has asked for yet. Desktop and editor clients that take a header work today.",
  },
  {
    type: 'h2',
    text: 'llms.txt',
  },
  {
    type: 'p',
    text: "v1.81 added https://checkmeup.net/llms.txt: a plain Markdown list of every page the sitemap lists, each with its title and description, for AI assistants that look for one. It is written from the same pages on every build, so it can't go stale. I'll be honest that it's an experiment: no AI search engine has said it reads the file. But people do find Checkmeup through ChatGPT now, and the file costs nothing to keep, so it stays for a month and goes if nothing changes.",
  },
  {
    type: 'h2',
    text: 'Also since v1.80',
  },
  {
    type: 'ul',
    items: [
      'Upgrading from one paid plan to another now changes your existing subscription instead of starting a second one; a checkout while a subscription exists is refused.',
      'Billing updates that arrive late or out of order no longer undo a newer change: an old update retried after a cancellation used to be able to bring the cancelled plan back. An update for a subscription other than your own is ignored.',
      "An SSL monitor's error alerts are capped at a fixed three per incident, now that the SSL form no longer has an alert limit.",
      "Each hour of an SSL or domain monitor's dashboard strip shows the status it had in that hour.",
    ],
  },
  {
    type: 'h2',
    text: 'Follow along',
  },
  {
    type: 'p',
    text: "If you use the MCP server, I'd like to hear what you asked it and what it got wrong: the feedback form in the app comes straight to me. Every decision behind this release, the key scopes included, is written down in the repo on GitHub.",
  },
  {
    type: 'signature',
    text: '— Andrew',
  },
]

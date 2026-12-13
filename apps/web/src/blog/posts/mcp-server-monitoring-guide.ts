import type { ContentBlock } from '../types'

export const content: ContentBlock[] = [
  {
    type: 'p',
    text: "The backup script went into the crontab at eleven at night, with a note to set up a monitor for it in the morning. By morning there was other work, and the job ran unwatched for five weeks until the disk it wrote to filled up and it stopped. Nothing about that failure is technical: a [dead man's switch](/blog/cron-job-monitoring-guide) would have caught it on the first night. What it lacked was the two minutes of switching to another tab, signing in and filling in a form, at the one moment you know the job exists. An MCP server moves those two minutes into the editor you're already in.",
  },
  {
    type: 'h2',
    text: 'What an MCP server for monitoring actually does',
  },
  {
    type: 'p',
    text: 'The Model Context Protocol is a standard way for an AI assistant to call tools outside itself. A monitoring service that speaks it publishes a short list of tools, each a function with typed arguments: list the monitors, read one, create one of a given type. Cursor, Claude Code and other MCP clients connect to it over HTTPS with an API key, read the list, and from then on the assistant can call those tools when your request calls for them.',
  },
  {
    type: 'p',
    text: 'So "add a monitor for this backup job and wire it up" becomes two things the assistant does in one go: it calls the create tool with a name and the schedule it read from your crontab, and gets back a ping URL; then it edits the crontab line so the job calls that URL when it finishes. "Is anything down?" becomes a call to the list tool and a one-line answer. The monitoring itself is unchanged. The server checks your sites and waits for your pings exactly as it does for monitors made in its web app; only the way you create and query them is new.',
  },
  {
    type: 'h2',
    text: 'What the assistant can get wrong',
  },
  {
    type: 'p',
    text: 'The assistant creates the monitor you described, or the one it thinks you described, and a monitor is only as right as its settings. Three mistakes are worth watching for. It can read a schedule loosely: "nightly" turned into 0 0 * * * when the job really runs at 3:15. It can leave the grace period at its default when the job takes forty minutes, so every run is flagged late. And it can put the ping where it runs even when the job fails: on its own line, or after a semicolon, instead of after &&.',
  },
  {
    type: 'p',
    text: "None of these show up as errors. The tool call succeeds, the monitor exists, and the first sign of a mistake is a false alarm a day later, or worse, no alarm when the job really breaks. The protocol makes creating monitors cheap; it doesn't make the assistant's understanding of your job correct. That part is still yours to check.",
  },
  {
    type: 'h2',
    text: 'Setting up monitoring from your editor in three steps',
  },
  {
    type: 'h3',
    text: '1. Make a key for the editor, and only let it write if you need it to',
  },
  {
    type: 'p',
    text: "Reading monitors is harmless; creating them changes your account and counts against your plan. A good server lets a key do one or the other, so make the scope match the job: a read-only key if you only want to ask what's down, a read-write key if the assistant should set monitors up. Give each machine or editor a key of its own and label it, so you can revoke one without breaking your CI scripts, which should keep their own read-only keys. Keys are made in the app under Settings, API keys, on any plan, the free one included; the [MCP server's docs](/docs#mcp) show both scopes.",
  },
  {
    type: 'h3',
    text: '2. Connect the client',
  },
  {
    type: 'p',
    text: 'For Checkmeup, Claude Code takes one command, with the key sent as a header:',
  },
  {
    type: 'code',
    lang: 'bash',
    text: 'claude mcp add --transport http checkmeup https://checkmeup.net/api/v1/mcp --header "X-API-Key: cmu_live_..."',
  },
  {
    type: 'p',
    text: 'Cursor reads the same two things, the URL and the header, from ~/.cursor/mcp.json:',
  },
  {
    type: 'code',
    lang: 'json',
    text: '{\n  "mcpServers": {\n    "checkmeup": {\n      "url": "https://checkmeup.net/api/v1/mcp",\n      "headers": { "X-API-Key": "cmu_live_..." }\n    }\n  }\n}',
  },
  {
    type: 'p',
    text: 'Then ask something read-only first, such as "list my monitors". If the answer matches what you see in the web app, the connection and the key work.',
  },
  {
    type: 'h3',
    text: '3. Ask with the details a monitor needs',
  },
  {
    type: 'p',
    text: 'The assistant fills in what you leave out with defaults, so say what matters: the exact schedule, how long the job can run, and which [client or project](/blog/monitoring-many-clients) it belongs to. A request like this leaves little to guess:',
  },
  {
    type: 'blockquote',
    text: 'Create a cron monitor "Nightly backup" for the 15 3 * * * job in this crontab, with a 30-minute grace period, in the project Acme. Add the ping to the end of the line so it only runs if the backup succeeds.',
  },
  {
    type: 'p',
    text: 'What you want back is a crontab line where the ping depends on the job:',
  },
  {
    type: 'code',
    lang: 'bash',
    text: '15 3 * * * /usr/local/bin/backup.sh && curl -fsS --retry 3 https://checkmeup.net/ping/YOUR_TOKEN',
  },
  {
    type: 'p',
    text: 'The same goes for a site: "watch the uptime, certificate and domain of client.com, in the project Client" makes three monitors, grouped so an alert names the client it concerns.',
  },
  {
    type: 'h2',
    text: 'What to look for in a monitoring MCP server',
  },
  {
    type: 'ul',
    items: [
      'Scoped keys: a key that can only read, and writing as an explicit choice, so a key you pasted into a CI script years ago cannot start creating things',
      'The same checks as the web app: validation, plan limits and default alert channels applied to monitors the assistant makes, rather than a back door around them',
      "Results the assistant can act on: a cron monitor's ping URL in the response, so it can wire the job up without you copying anything",
      "No destructive tools you didn't ask for: deleting or pausing monitors from a chat prompt is where a misread request costs the most",
      "An authentication method your client supports: a header-based API key works in editor and desktop clients, while web connectors such as claude.ai's want OAuth",
    ],
  },
  {
    type: 'h2',
    text: 'The mistake worth avoiding',
  },
  {
    type: 'p',
    text: 'Taking the assistant\'s "done" as proof. It confirms the tool call succeeded, not that the job will ping. Run the job once by hand, or wait for its first scheduled run, and look for the ping on the monitor before you trust it. A monitor that has never received a ping is a monitor you haven\'t tested, and the one you created from a chat window at eleven at night is the one most likely to have a typo in it.',
  },
  {
    type: 'divider',
  },
  {
    type: 'p',
    text: "[Checkmeup's MCP server](/docs#mcp), at https://checkmeup.net/api/v1/mcp, lists and reads monitors of all six types and creates cron, uptime, SSL and domain monitors, putting each in a project you name. A cron monitor comes back with its ping URL and a start URL for timing long runs. Keys are read-only unless you make them read-write, and monitors made through it go through the same validation, plan limits and default notification channels as the web app. It doesn't edit, pause or delete monitors.",
  },
  {
    type: 'signature',
    text: '— Andrew',
  },
  {
    type: 'cta',
    title: 'Create your next monitor without leaving the editor.',
    text: 'Make a read-write key, add the server to Claude Code or Cursor, and ask for the monitor while the job is still on screen.',
    to: '/docs#mcp',
    linkText: 'Set up the MCP server',
  },
]

import type { ContentBlock } from '../types'

export const content: ContentBlock[] = [
  {
    type: 'p',
    text: 'Most of these seven releases answer one question: can something go wrong with a monitor of yours and nobody hear about it? I went through every path from a failed check to an alert in your inbox and found more of them than I liked. Each one is closed now, with a test that failed before the fix. The rest is a guided start for new accounts and a handful of things the status page and the dashboard showed wrong.',
  },
  {
    type: 'h2',
    text: "An alert that didn't go out goes out again",
  },
  {
    type: 'p',
    text: "A down alert used to get one try. If every channel failed, and the Fallback email too, it was gone, and the monitor stayed down in silence. Now a down alert that didn't go out is sent again every 5 minutes, as long as the incident is open and the monitor still down, and the same holds for SSL errors and SSL and domain expiry warnings. When it was last tried lives in the database, so a restart or a deploy picks up where the last process left off.",
  },
  {
    type: 'p',
    text: 'Recovery alerts stay one-shot, on purpose. Losing one leaves a problem reported but not its end, which is annoying; losing a down alert leaves silence during the problem, which is the thing a monitor exists to prevent. An SMS whose carrier reports it failed, when it was the only channel that delivered, falls back to the email, and if that fails too, the alert goes back to its retry.',
  },
  {
    type: 'h2',
    text: 'Fewer ways to lose one in the first place',
  },
  {
    type: 'ul',
    items: [
      'A monitor is marked down and its incident opened in one database statement, and marked up and its incident resolved in one. Before, a failure between the two could leave a monitor down with no incident, which every later check skipped, so neither the down alert nor the recovery ever went out.',
      'A monitor has at most one open incident, so two checks racing each other can no longer alert twice.',
      'A check that finishes after you paused the monitor writes nothing, so it stays paused and sends no alert. Pausing a monitor that is down resolves its incident, without a recovery alert, instead of leaving it open for good.',
      "A crash in one monitor's check no longer takes the whole process down with every other monitor.",
      'The health check fails once the worker has finished no round of checks for 2 minutes, and an outside uptime service watches it, so a stuck worker gets noticed instead of quietly checking nothing.',
    ],
  },
  {
    type: 'h2',
    text: 'Domains',
  },
  {
    type: 'p',
    text: "A failed registry lookup used to clear a domain's expiry date, so a domain expiring while its registry's RDAP or WHOIS was down alerted nobody. The last known date is kept now, and the warnings and the expired alert still go out on it. And a domain that expires gets its alert even after all three warnings: before, they filled the default limit of three and the one that mattered most never went out. The free domain expiry checker also shows where a domain is in its lifecycle, such as active, in its grace period or in redemption, read from the registry's own status codes.",
  },
  {
    type: 'h2',
    text: 'Cron monitors',
  },
  {
    type: 'ul',
    items: [
      'Resuming a cron monitor that had pinged before picks it up from its next run, so a job that broke while it was paused alerts once it misses one. Before, a resumed monitor waited for a ping that might never come.',
      'The alert filter, "skip the first N failures", counts missed runs, not the 30-second rounds of checks in between.',
      "A run that passes its maximum duration while the monitor is paused doesn't alert until it's resumed.",
      'A start ping closes every run still open, so a run superseded by the next one is never flagged stuck, nor sends its recovery again on every later run.',
      "The schedule reads in words, and the dashboard's strip shows a daily job as up every hour since its first ping, not up for one hour in 48.",
    ],
  },
  {
    type: 'h2',
    text: 'Status pages and the dashboard',
  },
  {
    type: 'p',
    text: 'A status page colored a day red for any failed check, even one that its recheck 30 seconds later cleared, with no incident and no alert. Your visitors saw an outage that never happened. A day is red now when one of the monitor\'s incidents covered any part of it, so the bar agrees with your alerts. Days with no data are gray instead of green, and a monitor with no result yet reads "No data yet". SSL and domain monitors got a strip on the dashboard too, which v1.80 then made show each day\'s real status.',
  },
  {
    type: 'h2',
    text: "Uptime checks don't download what they don't read",
  },
  {
    type: 'p',
    text: 'An uptime check with no keyword or assertion read the whole response anyway, up to its timeout. A monitor pointed at a large file downloaded it on every check and could fill the server\'s connection, slowing everyone else\'s checks down. Without a keyword or assertion the body is now closed unread. With one, a body cut off by the timeout fails the check instead of being checked half-read, where a "does not contain" keyword could pass on half a page.',
  },
  {
    type: 'h2',
    text: 'A guided start',
  },
  {
    type: 'p',
    text: 'A new account used to land on an empty dashboard that said "Nothing to watch yet." It now shows two steps: add a first monitor, then give a client a status page. "Monitor it free" under a free checker carries the domain or host you just checked through sign-up, so step 1 offers that monitor in a form already filled in. A short welcome email goes out after sign-up, and one reminder two days later if there is still no monitor. Both come from a no-reply address but answer to me.',
  },
  {
    type: 'p',
    text: 'On the free plan, the two moments you outgrow it on status pages, adding a second one or hiding "Powered by Checkmeup", now show what the Solo plan costs and adds, with a button straight to its checkout, instead of a generic "view plans".',
  },
  {
    type: 'h2',
    text: 'Also these releases',
  },
  {
    type: 'ul',
    items: [
      'The alert limit is gone from the uptime, port, DNS and cron forms. Those monitors send one down alert per incident, so it never did anything there.',
      'Old checks and pings are pruned when the worker starts. The daily prune never ran: every deploy restarts the worker, several times a day, before its 24 hours were up.',
      "Sign-ups are counted from the server's own request log, as totals only, instead of from analytics that only see visitors who accept the cookie banner.",
      'The DNS monitoring guide says what DNS monitoring is up front, and the domain checker says plainly whether a domain has expired.',
    ],
  },
  {
    type: 'h2',
    text: 'Follow along',
  },
  {
    type: 'p',
    text: 'v1.80 carries on from here: status pages that stop calling an expiring certificate an outage, and expiry warnings at the days you pick. The full history and the decisions behind each change are on GitHub.',
  },
  {
    type: 'signature',
    text: '— Andrew',
  },
]

import type { ContentBlock } from '../types'

export const content: ContentBlock[] = [
  {
    type: 'p',
    text: 'Checkmeup\'s own status page told visitors we had a partial outage. We didn\'t. The certificate for checkmeup.net had 29 days left, which made its monitor "expiring soon", and the page painted all 90 days of its bar amber and set the banner to "Partial outage". The certificate worked fine the whole time, and Let\'s Encrypt was about to renew it, as it does about 30 days ahead. This release is about that page, and about what pulling on that thread turned up.',
  },
  {
    type: 'h2',
    text: 'Expiring soon is not an outage',
  },
  {
    type: 'p',
    text: 'A visitor to a status page wants to know whether the service works. A certificate or domain that is only expiring soon still works, and there is nothing a visitor can do about it anyway. So a public page now shows it as valid and green, with its days left beside it, and it no longer touches the banner or the badges. The warning is for you: the dashboard keeps showing it amber, and the alerts still go out.',
  },
  {
    type: 'h2',
    text: 'Each day of an SSL or domain bar is that day',
  },
  {
    type: 'p',
    text: "The amber bar had a deeper cause. SSL and domain monitors kept only their current status, so every past day of their bar was painted with today's: a certificate that broke this morning showed 90 red days, and one fixed this morning hid that it was ever broken. They now keep every change of status, and each day takes the worst status it had. A certificate that fails one day and is fixed the next shows one red day among green ones on the status page and its summary strip, and red hours on the dashboard only for as long as it failed.",
  },
  {
    type: 'p',
    text: "There is no history to fill in the days before this release, so those bars start gray and fill in over the next 90 days. I'd rather show nothing for those days than repeat today's status over them again.",
  },
  {
    type: 'h2',
    text: 'Expiry warnings at the days you pick',
  },
  {
    type: 'p',
    text: 'The warnings came at 30, 14 and 7 days before expiry, fixed. For a certificate that renews itself, the 30-day one lands just before the renewal, every cycle, and certificates keep getting shorter: the CA/Browser Forum caps them at 100 days from March 2027 and 47 from March 2029, and with a 47-day certificate a 30-day warning would be on for most of its life. A domain you renew by hand once a year is another matter, and 30 days of notice is right for it.',
  },
  {
    type: 'p',
    text: 'Each SSL and domain monitor now has an "Expiry warnings" setting with three choices: 30, 14 and 7 days; 14, 7 and 3; or 7, 3 and 1. New SSL monitors start at 14, 7 and 3, so a certificate that renews itself goes through a renewal without a single warning, and one whose renewal failed still leaves you two weeks. New domain monitors start at 30, 14 and 7. Monitors you already have keep 30, 14 and 7, since changing what someone relies on without asking is worse than a needless warning.',
  },
  {
    type: 'p',
    text: 'Three presets, not a free list of days, on purpose: every other alert setting is a short list too, and nobody has asked for days of their own yet. When someone does, it becomes a preset.',
  },
  {
    type: 'p',
    text: 'Two fixes came with it. A monitor first checked at 10 days left warned for 14 days, then the next day warned again for 30 days, which was stale by then; a check now sends at most one warning, for the lowest threshold crossed. And the "Alert limit" and "Alert filter" settings, meant for a check that keeps failing, held warnings back too: a limit of 1 dropped the 7 and 3-day warnings, the most urgent ones, and the filter delayed a daily warning by days. Warnings now always go out, and the SSL and domain forms drop both settings. No SSL or domain monitor had either changed from its default.',
  },
  {
    type: 'h2',
    text: 'Checks on time',
  },
  {
    type: 'p',
    text: 'While looking at the SSL checks I measured how far apart checks really run. Every uptime, port and DNS monitor in production ran 30 seconds slower than its interval: 5 minutes as 330 seconds, 10 as 630. The next check was due an interval after the last one finished, and the worker looks for due checks every 30 seconds, so each check landed just after a look and waited for the next. It is now due an interval after the last one was due. A 1-minute interval, on paid plans, would have run every 90 seconds; none was set in production.',
  },
  {
    type: 'p',
    text: 'The daily SSL and domain checks drifted the same way, a little later every day, and now and then skipped a day. They now run once each day, at the time of day the monitor was created.',
  },
  {
    type: 'h2',
    text: 'One worker during a deploy',
  },
  {
    type: 'p',
    text: "Each deploy starts the new server beside the old one and stops the old one once the new one answers. For up to a minute both were checking monitors, so one could be checked twice, and in the worst case alerted twice. The worker now takes a lock in the database before each round of checks, and the new one waits until the old one has stopped. This release's own deploy wasn't covered yet, since the old server didn't have the lock; it is from the next one on.",
  },
  {
    type: 'h2',
    text: 'Also this release',
  },
  {
    type: 'ul',
    items: [
      'The days left on an SSL or domain monitor are colored by its status, so they turn amber at the first warning you picked, not at a fixed 30 days.',
      'The docs, the SSL and domain pages and the free checkers say which warnings each kind of monitor starts with, and the status page docs explain how SSL and domain bars read.',
      "A database migration now keeps the release before it working on the new schema, since that release keeps running beside it during a deploy and comes back on a rollback. It's written down in the project's decisions on GitHub.",
    ],
  },
  {
    type: 'h2',
    text: 'Follow along',
  },
  {
    type: 'p',
    text: 'Next, the alert limit and filter leave SSL and domain monitors for good, a release after the forms stopped offering them. In a couple of days I will check that the intervals in production match what they say. The full history and the decisions behind it are on GitHub.',
  },
  {
    type: 'signature',
    text: '— Andrew',
  },
]

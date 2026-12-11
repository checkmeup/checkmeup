<template>
  <section id="status-pages" class="scroll-mt-24">
    <h2 class="mb-4 text-[26px] font-semibold tracking-[-0.03em] text-[var(--text-strong)]">Status pages</h2>
    <p class="text-sm leading-relaxed mb-4 text-[var(--text-dim)]">
      Create a public status page at
      <code class="rounded-md bg-[var(--surface-raised)] px-1.5 py-0.5 font-mono text-[0.85em]"
        >checkmeup.net/status/your-slug</code
      >
      and add any of your monitors to it. Visitors see live status and incident history — no
      login required, nothing to install on their end.
    </p>
    <p class="text-sm leading-relaxed mb-4 text-[var(--text-dim)]">
      There's no subdomain or DNS setup. Status pages live on the same domain by design, which
      means freelancers and agencies can share a clean link with clients in seconds instead
      of provisioning DNS for every account.
    </p>
    <p class="text-sm leading-relaxed mb-4 text-[var(--text-dim)]">
      Each monitor on the page has a 90-day bar, one segment per day, red for a day it was down.
      SSL and domain monitors are checked once a day, and each day of their bar shows the status
      the certificate or domain had that day, so one that failed yesterday and was fixed shows
      one red day. A certificate or domain that is only expiring soon still works, so visitors
      see it as valid, with its days left; the warning is yours, in the app and in your alerts.
    </p>
    <p class="text-sm leading-relaxed mb-4 text-[var(--text-dim)]">
      Every status page also has embeddable <strong class="text-[var(--text-strong)]"
        >status badges</strong
      > — an overall-status SVG for the page, plus one per monitor on it. Copy the Markdown or
      HTML snippet from the status page's detail view (each links back to the public page) and
      drop it in a README, wiki, or internal dashboard.
    </p>
    <p class="text-sm leading-relaxed mb-4 text-[var(--text-dim)]">
      Each status page also has a <strong class="text-[var(--text-strong)]">layout</strong>
      choice in its edit settings: the original single-column layout, or a wider grid that lays
      monitors out two-per-row with incidents in a sidebar — better suited to a page watching a
      lot of monitors. Set per page and available on every plan.
    </p>
    <p class="text-sm leading-relaxed text-[var(--text-dim)]">
      On Solo and above, each status page has a
      <strong class="text-[var(--text-strong)]">hide branding</strong> toggle in its edit
      settings that removes the "Powered by Checkmeup" line and FAQ/Terms/Privacy links from
      the public footer — set per page, so you can leave it on for some pages and off for
      others.
    </p>
  </section>
</template>

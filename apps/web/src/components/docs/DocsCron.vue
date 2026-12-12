<template>
  <section id="cron" class="scroll-mt-24">
    <h2 class="mb-4 text-[26px] font-semibold tracking-[-0.03em] text-[var(--text-strong)]">
      Cron job monitoring
    </h2>
    <p class="text-sm leading-relaxed mb-4 text-[var(--text-dim)]">
      Create a cron monitor and you'll get a unique ping URL. Call it at the end of your job —
      if the ping doesn't arrive on schedule, you get alerted.
    </p>
    <pre
      class="mb-4 overflow-x-auto rounded-[14px] bg-[var(--surface-subtle)] p-5 font-mono text-[13px] leading-relaxed text-[var(--text)]"
    ><code># Chain the ping onto the job with &amp;&amp;, so it is sent only when the job exits 0
your-job.sh &amp;&amp; curl -fsS -m 10 --retry 3 https://checkmeup.net/ping/&lt;your-monitor-token&gt;

# Optional: also ping /start when the job begins, to detect a stuck run
curl -fsS -m 10 https://checkmeup.net/ping/&lt;your-monitor-token&gt;/start; your-job.sh &amp;&amp; curl -fsS -m 10 --retry 3 https://checkmeup.net/ping/&lt;your-monitor-token&gt;</code></pre>
    <p class="text-sm leading-relaxed mb-4 text-[var(--text-dim)]">
      <code class="rounded-md bg-[var(--surface-raised)] px-1.5 py-0.5 font-mono text-[0.85em]"
        >&amp;&amp;</code
      >
      trusts your job's exit code, so make a failure end in a non-zero exit: start a shell script
      with
      <code class="rounded-md bg-[var(--surface-raised)] px-1.5 py-0.5 font-mono text-[0.85em]"
        >set -euo pipefail</code
      >. The
      <code class="rounded-md bg-[var(--surface-raised)] px-1.5 py-0.5 font-mono text-[0.85em]"
        >-m 10</code
      >
      timeout keeps a slow network from holding the job open into its next run.
    </p>
    <ul class="space-y-2 text-sm text-[var(--text-dim)]">
      <li class="flex items-start gap-2">
        <span
          class="flex-shrink-0 w-1.5 h-1.5 rounded-full mt-1.5 bg-[var(--accent)]"
        ></span>
        <span
          ><strong class="text-[var(--text-strong)]">Schedule presets</strong> — every hour,
          every 30 minutes, daily at a fixed time, or weekdays only. Standard cron expressions
          also work.</span
        >
      </li>
      <li class="flex items-start gap-2">
        <span
          class="flex-shrink-0 w-1.5 h-1.5 rounded-full mt-1.5 bg-[var(--accent)]"
        ></span>
        <span
          ><strong class="text-[var(--text-strong)]">Grace period</strong> — how late a ping
          can arrive before it counts as missed. Choose from 1 minute up to 1 hour, depending
          on how tight your job's timing is.</span
        >
      </li>
      <li class="flex items-start gap-2">
        <span
          class="flex-shrink-0 w-1.5 h-1.5 rounded-full mt-1.5 bg-[var(--accent)]"
        ></span>
        <span
          ><strong class="text-[var(--text-strong)]">Execution history</strong> — every ping
          is logged, so you can see exactly when a job ran and how that compares to its
          schedule. If the job also sends a start ping, the log shows how long that run
          took.</span
        >
      </li>
      <li class="flex items-start gap-2">
        <span
          class="flex-shrink-0 w-1.5 h-1.5 rounded-full mt-1.5 bg-[var(--accent)]"
        ></span>
        <span
          ><strong class="text-[var(--text-strong)]">Stuck run detection</strong> — send a
          start ping when the job begins, set a max run duration on the monitor, and you'll
          get a distinct alert if a run is still going once that time is up — instead of
          waiting on the completion ping that a stuck job will never send. Off by default;
          monitors that only send the completion ping are unaffected.</span
        >
      </li>
      <li class="flex items-start gap-2">
        <span
          class="flex-shrink-0 w-1.5 h-1.5 rounded-full mt-1.5 bg-[var(--accent)]"
        ></span>
        <span
          ><strong class="text-[var(--text-strong)]">Attach custom data to a ping</strong> —
          add query params to the ping URL and they're stored with that ping, e.g.
          <code class="rounded-md bg-[var(--surface-raised)] px-1.5 py-0.5 font-mono text-[0.85em]"
            >curl -fsS
            "https://checkmeup.net/ping/&lt;token&gt;?build=142&amp;state=success"</code
          >. Capped at 20 key/value pairs, 64 characters per key, 256 per value — extra pairs
          are silently dropped rather than failing the ping. Only the most recent ping's data
          is kept (each ping overwrites it, it isn't a history). Read it back through the
          <a href="#api" class="underline text-[var(--accent)]">public API</a
          >.</span
        >
      </li>
    </ul>
  </section>
</template>

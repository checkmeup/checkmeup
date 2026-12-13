<script setup lang="ts">
// The home page's MCP section: a session in an editor's assistant, as the
// server answers it (mcp.go's create_cron_monitor and list_monitors). A
// picture of the workflow, not a live terminal, so it is static text the
// prerender keeps; the ping token is the one PingSimulator shows. A light
// panel, as the showcase's other mini-UIs: a dark terminal beside the copy
// weighed the section down.
const ping = 'https://checkmeup.net/ping/k7f2c9'
</script>

<template>
  <figure
    class="overflow-hidden rounded-xl border border-[var(--border)] bg-[var(--surface)] font-mono text-ui leading-[1.75] text-[var(--text)] shadow-[var(--shadow-card)]"
    aria-label="An editor's assistant creating a cron monitor through Checkmeup's MCP server"
  >
    <div
      class="flex min-h-8 items-center justify-between gap-3 border-b border-[var(--border)] bg-[var(--surface-subtle)] px-4 py-1.5 text-xs text-[var(--text-muted)]"
    >
      <span>claude · ~/acme-shop</span>
      <span>MCP · checkmeup</span>
    </div>
    <div class="flex flex-col gap-3 overflow-x-auto px-4 py-4">
      <p><span class="text-[var(--text-muted)]">&gt;</span> add a cron monitor for the nightly backup in backup.sh</p>
      <div>
        <p><span class="text-[var(--accent)]">●</span> checkmeup · create_cron_monitor</p>
        <p class="pl-[2ch] text-[var(--text-muted)]">Nightly backup · 0 3 * * * · 10 min grace</p>
      </div>
      <div>
        <p><span class="text-[var(--accent)]">●</span> Edited backup.sh</p>
        <!-- On phones the line wraps like a terminal's, under its own text;
             wider, it stays one line. -->
        <p class="pl-[4ch] -indent-[2ch] break-all sm:break-normal sm:whitespace-nowrap">
          <span class="text-[var(--accent)]">+</span> curl -fsS {{ ping }} &gt; /dev/null
        </p>
      </div>
      <p>The monitor is live. If tonight's run hasn't pinged by 3:10, you get an alert.</p>
      <p class="mt-1"><span class="text-[var(--text-muted)]">&gt;</span> is anything down?</p>
      <div>
        <p><span class="text-[var(--accent)]">●</span> checkmeup · list_monitors</p>
        <p class="pl-[2ch]">All 9 monitors are up. acme-shop.com's certificate expires in 12 days.</p>
      </div>
    </div>
  </figure>
</template>

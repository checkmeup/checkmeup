<script setup lang="ts">
const tools = [
  { name: 'list_monitors', does: 'lists every monitor, of all six types, with its status and Project' },
  { name: 'get_monitor', does: "reads one monitor's status, as the public API returns it" },
  { name: 'create_cron_monitor', does: 'creates a cron monitor and returns its ping and start URLs' },
  { name: 'create_uptime_monitor', does: 'creates an uptime monitor for a URL' },
  { name: 'create_ssl_monitor', does: "creates a monitor for a hostname's certificate" },
  { name: 'create_domain_monitor', does: "creates a monitor for a domain's registration" },
]
</script>

<template>
  <section id="mcp" class="scroll-mt-24">
    <h2 class="mb-4 text-[26px] font-semibold tracking-[-0.03em] text-[var(--text-strong)]">
      MCP server
    </h2>
    <p class="text-sm leading-relaxed mb-4 text-[var(--text-dim)]">
      Check on your monitors and create new ones without leaving your editor: Cursor, Claude Code
      and other MCP clients connect to Checkmeup's MCP server at
      <code class="rounded-md bg-[var(--surface-raised)] px-1.5 py-0.5 font-mono text-[0.85em]"
        >https://checkmeup.net/api/v1/mcp</code
      >
      with an API key from
      <strong class="text-[var(--text-strong)]">Settings → API keys</strong>, sent as an
      <code class="rounded-md bg-[var(--surface-raised)] px-1.5 py-0.5 font-mono text-[0.85em]"
        >X-API-Key</code
      >
      header. Any key can list and read monitors; creating one needs a key made
      <strong class="text-[var(--text-strong)]">read-write</strong>. Keys are read-only unless you
      pick read-write when you create them. The server takes 60 requests a minute per key.
    </p>
    <p class="text-sm leading-relaxed mb-2 text-[var(--text-dim)]">In Claude Code:</p>
    <pre
      class="mb-4 overflow-x-auto rounded-[14px] bg-[var(--surface-subtle)] p-5 font-mono text-[13px] leading-relaxed text-[var(--text)]"
    ><code>claude mcp add --transport http checkmeup https://checkmeup.net/api/v1/mcp --header "X-API-Key: cmu_live_..."</code></pre>
    <p class="text-sm leading-relaxed mb-2 text-[var(--text-dim)]">
      In Cursor, in
      <code class="rounded-md bg-[var(--surface-raised)] px-1.5 py-0.5 font-mono text-[0.85em]"
        >~/.cursor/mcp.json</code
      >:
    </p>
    <pre
      class="mb-4 overflow-x-auto rounded-[14px] bg-[var(--surface-subtle)] p-5 font-mono text-[13px] leading-relaxed text-[var(--text)]"
    ><code>{
  "mcpServers": {
    "checkmeup": {
      "url": "https://checkmeup.net/api/v1/mcp",
      "headers": { "X-API-Key": "cmu_live_..." }
    }
  }
}</code></pre>
    <p class="text-sm leading-relaxed mb-2 text-[var(--text-dim)]">The tools:</p>
    <ul class="mb-4 space-y-1 text-sm leading-relaxed text-[var(--text-dim)]">
      <li v-for="t in tools" :key="t.name">
        <code class="rounded-md bg-[var(--surface-raised)] px-1.5 py-0.5 font-mono text-[0.85em]">{{
          t.name
        }}</code>
        — {{ t.does }}
      </li>
    </ul>
    <p class="text-sm leading-relaxed text-[var(--text-dim)]">
      A monitor created through MCP is the same as one made in the app: it takes the form's
      defaults for any field the assistant leaves out, alerts on your enabled notification
      channels, and counts against your plan's monitors and minimum interval. Name a Project and the
      monitor goes in the one with that name, or a new one if you have none.
    </p>
  </section>
</template>

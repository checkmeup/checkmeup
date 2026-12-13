<template>
  <section id="telegram" class="scroll-mt-24">
    <h2 class="mb-4 text-title font-semibold text-[var(--text-strong)]">Telegram alerts</h2>
    <p class="text-base mb-4 text-[var(--text)]">
      Every monitor type can alert through Telegram. Set it up in
      <strong class="text-[var(--text-strong)]">Settings → Notification channels</strong>:
    </p>
    <ol class="space-y-2 text-base list-decimal list-inside text-[var(--text)]">
      <li>
        Open
        <a
          href="https://t.me/checkmeupnet_bot"
          target="_blank"
          rel="noopener noreferrer"
          class="underline text-[var(--accent)]"
          >@checkmeupnet_bot</a
        >
        in Telegram and send
        <code class="inline-code"
          >/start</code
        >.
      </li>
      <li>The bot replies with your Chat ID.</li>
      <li>
        In Settings → Notification channels, click
        <strong class="text-[var(--text-strong)]">Add channel</strong>, choose Telegram, paste
        your Chat ID, and click
        <strong class="text-[var(--text-strong)]">Send test message</strong> to confirm it
        works.
      </li>
    </ol>
    <p class="text-base mt-4 text-[var(--text)]">
      Each outage sends one down alert and, once it's over, one recovery alert. SSL and domain
      monitors send one warning at each of their three expiry thresholds; a check that keeps
      failing repeats its alert once a day, at most three times. The recovery alert always sends.
    </p>
  </section>
</template>

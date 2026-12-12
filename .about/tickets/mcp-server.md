# Build the MCP server at /api/v1/mcp to list, read and create monitors

2026-12-12

## Symptom

Task: build PRD mcp-server, so a developer can create a cron, uptime, SSL or domain monitor and read their monitors' status from Cursor, Claude Code or another MCP client, and Checkmeup can be listed in MCP server directories. Now, because the founder is looking for channels that bring developers before the first paid customer.

## Evidence

- An API key can only read one monitor's status by type and id today: the public routes are six `GET .../status` endpoints (`apps/api/internal/server/server.go:369`); nothing lists an org's monitors through a key.
- Keys have no scope yet: `RequireAPIKey` (`apps/api/internal/middleware/apikey.go:27`) checks only that the key is valid, and the key card says "Keys are read-only for now" (`apps/web/src/components/ApiKeysCard.vue:97`). ADR auth (2026-12-12) now says the scope lands with this endpoint, checked per MCP tool.
- Creating a monitor already refuses an interval below the plan's minimum rather than raising it (`apps/api/internal/handler/monitor_limits.go:40`), and attaches the org's default notification channels when none are named (`applyMonitorNotificationChannels`, `apps/api/internal/handler/monitors.go:172`).
- The server's `WriteTimeout` is 30 s (`apps/api/internal/server/server.go:408`), which would cut a long-lived streamed response.

## Acceptance criteria

- Every acceptance criterion of PRD mcp-server holds, each linked there to the test that checks it.
- The migration adding the key scope keeps the release before working on the new schema (ADR infrastructure): the column has a default, and every key that exists when it runs is read-only.
- The key card no longer says keys are read-only for now; it says what each scope allows.

## Comments

### 2026-12-12 · fix option: the official Go MCP SDK

`github.com/modelcontextprotocol/go-sdk` serves the Streamable HTTP transport and the tool schema from Go structs, so the protocol details (initialize, `tools/list`, tool errors) aren't written by hand. Its cost is a dependency, and its handler has to sit behind the existing `RequireAPIKey` and a per-key `httprate` limiter in the `/api/v1` route group. Check before adopting it that it can answer each `POST` with plain JSON and no session, so the 30 s `WriteTimeout` never cuts a stream.

### 2026-12-12 · fix option: JSON-RPC by hand

Stateless Streamable HTTP with JSON replies only needs `initialize`, `notifications/initialized`, `tools/list` and `tools/call`: a few hundred lines with no dependency (Guideline go: the standard library first). Its cost is keeping up with protocol versions by hand, and every client's quirks fall on this code.

### 2026-12-12 · fix option: where the create tools get their checks

The REST handlers hold the validation, plan limits and default channels inline. Either the MCP tools call the same handler code through an in-process request (no duplication, but a tool error has to be read back from an HTTP response), or that logic moves into functions both call (cleaner errors, a larger diff to four handlers). The second keeps "the same validation as the app" true by construction.

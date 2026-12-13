# MCP server: read and create monitors from an AI assistant

## Problem

A developer working in Cursor, Claude Code or another MCP client who writes a cron job or ships a site has to leave the editor, sign in to Checkmeup and fill in a form to monitor it, so the monitor often never gets made. Checkmeup is also missing from the MCP server directories developers now browse for tools, a free place to be found that a young domain lacks.

## Users

Developers who already use an MCP client, on any plan, with an API key of their org (PRD public-api). Not for people using claude.ai or ChatGPT connectors, which sign in with OAuth, not an API key.

## Success signal

Orgs other than the founder's that created a monitor through the MCP server: from 0 to 3. Qualitatively: Checkmeup is listed in at least three MCP server directories.

## Scope

- One MCP endpoint at `/api/v1/mcp` (ADR api), authenticated by `X-API-Key` like the public API (ADR auth), with its own limit of 60 HTTP requests a minute per key (ADR limits).
- A tool to list the org's monitors of all six types, each with its id, name, type, status (the stored value the public API returns: `waiting`, `up`, `down`, `paused`, `expiring_soon`, `expired` or `error`) and Project.
- A tool to read one monitor by its type and id, returning what the public API's status endpoint returns for it.
- A tool each to create a cron, uptime, SSL or domain monitor. Each takes the fields that type's form in the app asks for; any left out take the form's defaults. A name is required for a cron monitor; for the other three it defaults to the URL's host or the domain. An optional Project name puts the monitor in that Project, matched ignoring case, and creates the Project if none matches. A cron monitor's result includes its ping URL and its start URL.
- A monitor created through MCP is checked like one created in the app: the same validation and error messages as the API gives the app, the same plan limits and minimum interval, and the org's default notification channels.
- Key scope, as ADR auth sets for the first write through an API key: a key is read-only or read-write, chosen when it is created, read-only unless the user picks read-write; keys made before this ships become read-only. Any key can call the reading tools; only a read-write key can create. ADR auth changes with it: its scope arrives with this endpoint rather than with a non-`GET` route under `/api/v1/public`, and is checked per tool, since every MCP message is a `POST`.
- A failed tool call (a read-only key, a plan limit, invalid input, an unknown id) answers with an MCP tool error carrying the message; only a missing or bad key (`401`) and the rate limit (`429`) answer at the HTTP level, in ADR api's error format.
- A docs section: the endpoint URL, a config snippet for Claude Code and for Cursor, and the tools.

## Non-goals

- Editing, pausing or deleting monitors; creating port and DNS monitors; status pages, notification channels, incidents and maintenance windows.
- OAuth, and with it claude.ai and ChatGPT connectors (ADR auth: no `Authorization` header).
- Write endpoints in the REST public API: the MCP tools are the only write path an API key gets.
- Listing in MCP directories: the founder submits it, as with the awesome lists.

## Anti-goals

- An assistant can create monitors past the org's plan limits, or in another org.
- Every key issued before this can suddenly create monitors.

## Acceptance criteria

- A request to `/api/v1/mcp` without a key, or with an invalid or revoked one, gets `401`.
  → test: apps/api/internal/server/server_test.go "TestRoutes_MCPRequiresAValidKey"
- With a valid key, listing monitors returns every monitor of the key's org, of all six types, each with its id, name, type, status and Project, and none of another org's.
  → test: apps/api/internal/handler/mcp_test.go "TestMCPListMonitors_ReturnsEveryMonitorOfTheKeysOrgAndNoneOfAnothers"
- Reading an uptime monitor by its type and id returns the same fields, with the same values, as the public API's uptime status endpoint does for it; another org's monitor id answers with a tool error saying it was not found.
  → test: apps/api/internal/handler/mcp_test.go "TestMCPGetMonitor_UptimeMatchesThePublicStatusEndpoint"
  → test: apps/api/internal/handler/mcp_test.go "TestMCPGetMonitor_AnotherOrgsMonitorIsNotFound"
- With a read-write key, creating an uptime monitor for `https://example.com` without a name or interval makes one named `example.com` in the key's org, with the form's default interval, attached to the org's default notification channels.
  → test: apps/api/internal/handler/mcp_test.go "TestMCPCreateUptimeMonitor_DefaultsNameIntervalAndChannels"
  → test: apps/api/internal/handler/mcp_test.go "TestMCPCreateSSLAndDomainMonitor_NameDefaultsToTheHostOrDomain"
- Creating a cron monitor returns its ping URL and start URL.
  → test: apps/api/internal/handler/mcp_test.go "TestMCPCreateCronMonitor_ReturnsPingAndStartURLs"
- Creating a monitor with Project name `acme` when a Project `Acme` exists puts it in `Acme`; with a name no Project has, it creates that Project.
  → test: apps/api/internal/handler/mcp_test.go "TestMCPCreateMonitor_ProjectNameMatchesIgnoringCaseOrIsCreated"
  → test: apps/api/internal/handler/mcp_test.go "TestMCPCreateMonitor_RefusesANewProjectPastTheOrgsCap"
- Creating a monitor with a read-only key answers with a tool error saying the key is read-only, and nothing is created.
  → test: apps/api/internal/handler/mcp_test.go "TestMCPCreateMonitor_ReadOnlyKeyIsRefusedAndCreatesNothing"
- A key that existed before the scope was added is read-only.
  → test: apps/api/internal/handler/api_keys_test.go "TestAPIKeyScope_AKeyInsertedWithoutAScopeIsReadOnly"
  → test: apps/api/internal/handler/mcp_test.go "TestMCPCreateMonitor_AKeyFromBeforeTheScopeIsReadOnly"
- Creating a monitor in an org at its plan's monitor limit answers with a tool error saying the limit is reached, and neither the monitor nor a new Project is created.
  → test: apps/api/internal/handler/mcp_test.go "TestMCPCreateMonitor_AtPlanLimitCreatesNeitherMonitorNorProject"
- Creating an uptime monitor with an interval below the plan's minimum answers with a tool error saying so, and nothing is created, as the API refuses it from the app (PRD billing).
  → test: apps/api/internal/handler/mcp_test.go "TestMCPCreateUptimeMonitor_IntervalBelowPlanMinimumIsRefused"
- Creating an uptime monitor with a URL that isn't `http` or `https`, or a cron monitor with an invalid schedule, answers with a tool error carrying the API's own message for it, and nothing is created.
  → test: apps/api/internal/handler/mcp_test.go "TestMCPCreateMonitor_InvalidInputCarriesTheAPIsMessage"
- A 61st request in a minute to `/api/v1/mcp` on one key gets `429` with `Retry-After`.
  → test: apps/api/internal/server/server_test.go "TestRoutes_MCPIsRateLimitedPerKey/a 61st request in a minute on one key gets 429 with Retry-After"
- Creating a key offers read-only and read-write, with read-only preselected; a create request that names no scope makes a read-only key; the key list shows each key's scope.
  → test: apps/web/src/components/ApiKeysCard.test.ts "offers read-only and read-write with read-only preselected"
  → test: apps/web/src/components/ApiKeysCard.test.ts "creates a key with the scope picked"
  → test: apps/web/src/components/ApiKeysCard.test.ts "shows each key's scope"
  → test: apps/api/internal/handler/api_keys_test.go "TestCreateAPIKey_WithoutAScopeIsReadOnly"
  → test: apps/api/internal/handler/api_keys_test.go "TestCreateAPIKey_StoresTheReadWriteScope"
  → test: apps/api/internal/handler/api_keys_test.go "TestCreateAPIKey_RejectsAnUnknownScope"
  → test: apps/api/internal/handler/api_keys_test.go "TestListAPIKeys_ShowsEachKeysScope"
  → test: apps/api/internal/middleware/apikey_test.go "TestRequireAPIKey_PutsTheKeysScopeInTheContext"
- The docs show the endpoint URL and a config snippet for Claude Code and one for Cursor, each with the `X-API-Key` header.
  → test: apps/web/src/views/DocsView.test.ts "documents the MCP server with Claude Code and Cursor config snippets using X-API-Key"
- The homepage shows the MCP server in a section of its own after the monitor types, not in the hero, with a link to its setup in the docs.
  → test: apps/web/src/views/HomeView.test.ts "shows the MCP server after the monitor types, linking its setup"

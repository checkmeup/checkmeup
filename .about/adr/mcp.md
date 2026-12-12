# MCP server: transport, SDK and its listing in the MCP Registry

Date: 2026-12-12

The MCP server (PRD mcp-server) is a route of the API at `/api/v1/mcp` (ADR api), behind the public API's `X-API-Key` check (ADR auth) and its own limit per key (ADR limits); a key's scope is checked per tool, since every MCP message is a `POST`. It answers in the Streamable HTTP transport's stateless mode with JSON replies: one JSON body per `POST` and no session, so no stream outlives the server's 30-second write timeout and any instance can answer any request, deploys included.

It is built on the official Go SDK, `github.com/modelcontextprotocol/go-sdk`, rather than JSON-RPC by hand: the SDK keeps up with the protocol's versions and builds each tool's schema from its Go input and output types. A server is built per request for that request's key, sharing one schema cache.

It is listed in the official MCP Registry as `net.checkmeup/checkmeup`, described by `server.json` at the repo root. The `net.checkmeup` namespace is proven by the domain: the public half of an Ed25519 key is served at `/.well-known/mcp-registry-auth` (from `apps/web/public/`), and the private half is kept only in the founder's Bitwarden, never in the repo or CI. Publishing is by hand, `mcp-publisher login http --domain checkmeup.net --private-key …` then `mcp-publisher publish` from the repo root, and it is done again, with `version` in `server.json` raised to the release it ships in, only when the tools, the URL, the authentication or the listing's own fields (its website, its icons) change, not on every release: the listing describes the server, not the product's version.

## Considered options

- JSON-RPC by hand (initialize, `tools/list`, `tools/call`): no dependency, but every protocol revision and client quirk falls on this code.
- The SDK's stateful mode with SSE: sessions pinned to one instance and streams the write timeout would cut, for tools that all answer at once.
- `/mcp` at the root: the URL most MCP servers use, but outside the `/api/v1` group, its middleware and ADR api's rule.
- The `io.github.checkmeup` namespace: `mcp-publisher login github` can't publish to an organization, and the alternatives, an org owner's PAT or GitHub Actions OIDC, tie the listing to a GitHub account or to CI.
- Publishing from the release workflow: keeps the version current without a person, but puts the private key in GitHub secrets, where anyone able to change a workflow could publish under the domain.

## Consequences

- The registry's name can't be changed: moving to another namespace is a new listing, and the old one stays until it is deprecated.
- The registry checks the namespace, not the server's URL, so the domain proof must keep loading: `scripts/seo-check.sh` checks it. Losing the private key means a new key and a new proof file, nothing more.
- Revisit publishing by hand if the tools start changing with most releases.

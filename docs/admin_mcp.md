# Admin MCP server

`/mcp` lets an AI client such as Claude call the admin API (`/v1/admin/*`) **as the admin who connected it**. The API checks every call, the same as for the dashboard. The tools live in `core/adminmcp`.

## Turn it on

| Setting | |
|---|---|
| `BACKOFFICE_URL` | Origin of zakiverse-gg, e.g. `http://localhost:9999`. **Empty turns `/mcp` off** (404). |

The tables come from the migrations: `make apply`, or `make apply-existing` once on a database created before migrations existed.

## Connect Claude

1. Add the server:
   - Claude Code in this repo: `.mcp.json` already points at `http://localhost:8080/mcp`. Start the API, then run `/mcp` and choose to authenticate.
   - Claude Code elsewhere: `claude mcp add --transport http zakiverse-admin https://<api host>/mcp`
   - claude.ai and Claude Desktop: add a custom connector with `https://<api host>/mcp`. The API must be reachable from the internet over HTTPS.
2. The browser opens the dashboard's **Connect AI** page (`/admin/connect-mcp`). Log in with Discord if asked, check the account and client shown, and click **Connect**.
3. The same page lists your connections and disconnects them.

Who can connect: roles with the permissions for `/v1/admin/mcp/*`. `super_admin` has them all.

## Tools

| Tool | Does |
|---|---|
| `search_admin_routes` | Finds routes by words, matching domain, summary, path and request field names. An empty query lists the domains. |
| `describe_admin_route` | Shows one route's params, JSON body, response payload and error codes. |
| `admin_read` | Calls a GET route. `fields` (e.g. `["name","rarity"]`) keeps only those keys of each item; `id` is always kept. |
| `admin_write` | Calls a POST, PUT or DELETE route. Keep Claude's confirmation on for this one. |

- The route list is the `docs/openapi.json` built into the binary, so a new route appears once the API is rebuilt and restarted.
- `go run ./cmd/mcproutes <words>` runs the same search locally.
- `/v1/admin/mcp/*` is hidden on purpose: an AI must never approve or manage its own connection.
- Every reply starts with its environment, e.g. `[development (localhost:8080)] HTTP 200 GET /v1/admin/card`.
- A reply is capped at about 60 KB. Whole items are dropped from the end first, then long text is shortened, and `mcp_note` says what was left out.

## How it works

OAuth 2.1, as the MCP spec asks:

- `/.well-known/oauth-protected-resource/mcp` and `/.well-known/oauth-authorization-server` describe the endpoints. An unauthenticated `/mcp` call answers 401 pointing at them.
- `POST /mcp/oauth/register`: dynamic client registration. Accepted redirect URIs are Claude's own callbacks and `http://localhost`, `127.0.0.1` or `[::1]` on any port, which may differ between registering and signing in. A client no admin approves is forgotten after 30 days; an approved one is kept. PKCE (S256) is required.
- `GET /mcp/oauth/authorize` sends the browser to `<BACKOFFICE_URL>/admin/connect-mcp?request=<id>`. The page calls `POST /v1/admin/mcp/requests/{id}/approve` and goes back to the client with a one-time code. A request lasts 10 minutes.
- `POST /mcp/oauth/token` swaps the code for an access token (1 hour) and a refresh token (30 days, rotated on every use).
- Each tool call runs in-process through the API's own router, with a 5-minute JWT minted for that admin and the system key. Auth, permissions, rate limits and the access log apply as usual.

These endpoints sit outside `/v1`, so they do not need `X-System-Key`: an AI client cannot send it.

Security:

- Codes and tokens are stored only as SHA-256 hashes, and the token endpoint's body is never logged.
- The role is read from the database on every call, so a demoted admin loses access at once.
- A connection ends when the admin disconnects it or when it goes unused for 30 days. Logging out of the dashboard does **not** end it.

## Tests

- `go test ./core/adminmcp`: every admin route fits the tools, search, describe, tool calls.
- `go test ./src/handler/mcp_server` with `MCP_OAUTH_TEST_DSN` set to a **throwaway, migrated** database: the whole connect flow. It is skipped without that variable.

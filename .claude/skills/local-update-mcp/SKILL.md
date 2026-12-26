---
name: local-update-mcp
description: Keep the admin MCP server (/mcp, built on core/adminmcp) in step with the API. Run after any feature that adds, changes or removes an admin route, and before staging or shipping one. Checks every admin route still fits the MCP, the new routes are findable, and the MCP docs and instructions still tell the truth.
---

# Update the admin MCP server

`/mcp` builds its tools from the `docs/openapi.json` inside the binary, so most new routes need **no code change**. This skill proves that and catches the cases that do.

## Steps

1. **Spec is current**: `make gen-api` if handlers or routes changed.

2. **Guard test** must pass:
   ```bash
   go test ./core/adminmcp ./src/handler/mcp_server ./src/service/mcp_oauth ./src/router
   ```
   `TestEveryAdminRouteFitsTheMCP` fails on a shape the MCP cannot call: a non-JSON body, a GET with a body, an extra required header, a cookie. **Fix `core/adminmcp`, not the test.** If a shape really can't be supported, except it in the test by route and say so in `docs/admin_mcp.md`.

3. **Findable**: search the way an admin would ask; each new route must show up near the top:
   ```bash
   go run ./cmd/mcproutes <words>
   ```
   If not, improve the handler's `@Summary` / `@Description` and run `make gen-api`.

4. **Instructions and docs still true**: if something every admin call relies on changed (envelope, pagination, PUT/`null` semantics, auth), update `serverInstructions` in `core/adminmcp/tools.go`. If what the MCP can do changed, update `docs/admin_mcp.md`.

5. **If auth, JWTs or the system key changed**, run the connect flow with `MCP_OAUTH_TEST_DSN` set to a **throwaway, migrated** database (it is skipped otherwise), and check `src/app/(admin)/admin/connect-mcp` in `zakiverse-gg`.

6. **Report** one line per check, or "MCP: no change needed" with the search used and the ids it found.

## Gotchas

- A running API keeps its old route list until it is rebuilt and restarted.
- `/v1/admin/mcp/*` is hidden on purpose: an AI must never approve or manage its own connection.
- Never widen the MCP past admin routes, and never let `admin_read` call a non-GET.

## Reference

- Tools: [core/adminmcp/](../../../core/adminmcp/)
- Server and OAuth endpoints: [src/handler/mcp_server/](../../../src/handler/mcp_server/), [src/service/mcp_oauth/](../../../src/service/mcp_oauth/)
- Docs: [docs/admin_mcp.md](../../../docs/admin_mcp.md)

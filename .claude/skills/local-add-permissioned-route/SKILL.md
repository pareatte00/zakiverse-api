---
name: local-add-permissioned-route
description: Add a new admin route with permission gating and codegen refresh. Use for "add admin endpoint" or "gate this with permission".
---

# Add a permissioned admin route

1. **Add the route** to the admin group in `src/router/<resource>.go`, so the path is `/v1/admin/...`. The group already carries `AuthFirebase` and `EnforcePermission`; don't bypass either.

2. **Write the handler** in its own file under `src/handler/admin/<resource>/`, with:
   ```go
   // @Summary Delete a card tag
   // @Description A tag still used by a card cannot be deleted.
   // @Tag Admin / Card tag
   ```
   `@Summary` is required: it becomes the permission's description and is how an AI finds the route through `/mcp`.

3. **Regenerate**: `make gen-api` refreshes `core/permission/routes.gen.go` and `docs/openapi.json`.

4. **Grants**: the API syncs the route list at startup and gives `super_admin` everything. Any other role needs a `role_permission` row for the key, e.g. `GET:/v1/admin/<resource>`.

5. **Verify**: the route has a permission in the spec:
   ```bash
   node -e "console.log(require('./docs/openapi.json').paths['/v1/admin/...'].get['x-permission'])"
   ```
   Then call it as a `player`: it must answer 403.

6. **Admin MCP**: run `local-update-mcp`.

7. **Frontend**: add the call to `zakiverse-gg/src/lib/api/db/` if the dashboard uses it.

`// @OwnerScope` on a route line is supported by the codegen and permission tables, but no route uses it yet and no service applies the filter. Adding one means writing that filter in the service.

## Reference patterns

- Router: [src/router/card_tag.go](../../../src/router/card_tag.go)
- Handlers: [src/handler/admin/card_tag/](../../../src/handler/admin/card_tag/)

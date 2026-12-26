---
name: local-add-error-code
description: Add a new typed error code with @Http / @Locale annotations and refresh the codegen output. Use for "add error code", "new error type", or when codegen says a code is missing.
---

# Add a new error code

1. **Pick or create the category file**: `core/code/<category>.go`. Not `generated.go` or `error.go`.

2. **Declare the const** in the file's `const` block:
   ```go
   // @Http 409
   // @Locale EN "Cannot delete anime that has cards"
   // @Locale TH "ลบอนิเมะที่ยังมีการ์ดอยู่ไม่ได้"
   AnimeDeleteHasCards Code = "ANI-002"
   ```
   Both languages are required (`core/code/locale_test.go`). Reuse the file's prefix and take the next number; never reuse or renumber an existing code, because zakiverse-gg may match on it.

3. **Return it from service** as `code.I`:
   ```go
   return modelx.Anime{}, code.AnimeDeleteHasCards.Err().WithError(err)
   ```

4. **Declare it on every handler that can return it**, in the file's `// @ErrorCode` block (`var _ = []code.Code{...}`).

5. **Regenerate**: `make gen-code`, then `make gen-api` for the error enums in `docs/openapi.json`.

6. **Verify**: `go build ./... && go test ./core/code`.

## Reference patterns

- Codes: [core/code/anime.go](../../../core/code/anime.go)
- Returned with a field: [src/service/card_tag/update_one.go](../../../src/service/card_tag/update_one.go)
- Declared on a handler: [src/handler/admin/card_tag/delete_one.go](../../../src/handler/admin/card_tag/delete_one.go)

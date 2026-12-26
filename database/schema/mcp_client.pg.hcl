# An AI client (Claude and the like) registered through OAuth dynamic client
# registration before it asks an admin to connect the remote admin MCP server.
# Registration is open, so a row proves nothing: the redirect allowlist and the
# admin's own approval in the admin dashboard are what gate a connection.
table "mcp_client" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "name" {
    null    = false
    type    = text
    default = ""
  }
  column "redirect_uris" {
    null = false
    type = sql("text[]")
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }
  # Set when an admin approves a connection. Such a client keeps its registration.
  column "approved_at" {
    null = true
    type = timestamptz
  }

  primary_key {
    columns = [column.id]
  }

  check "mcp_client_redirect_uris_check" {
    expr = "cardinality(redirect_uris) > 0"
  }
}

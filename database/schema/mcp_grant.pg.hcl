# One admin's connection of an AI client to the remote admin MCP server, from
# the authorization request to the tokens the client holds.
#
# Codes and tokens are stored only as SHA-256 hashes, so this table alone cannot
# act as anyone. Disconnecting deletes the row.
table "mcp_grant" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "client_id" {
    null = false
    type = uuid
  }
  # NULL until the admin approves in the admin dashboard.
  column "account_id" {
    null = true
    type = uuid
  }
  column "redirect_uri" {
    null = false
    type = text
  }
  column "code_challenge" {
    null = false
    type = text
  }
  # The client's own OAuth state, echoed back on the redirect.
  column "state" {
    null    = false
    type    = text
    default = ""
  }
  column "resource" {
    null    = false
    type    = text
    default = ""
  }
  # Deadline to approve and then redeem the code.
  column "request_expires_at" {
    null = false
    type = timestamptz
  }
  column "code_hash" {
    null = true
    type = text
  }
  column "access_hash" {
    null = true
    type = text
  }
  column "access_expires_at" {
    null = true
    type = timestamptz
  }
  column "refresh_hash" {
    null = true
    type = text
  }
  column "refresh_expires_at" {
    null = true
    type = timestamptz
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }
  column "approved_at" {
    null = true
    type = timestamptz
  }
  column "last_used_at" {
    null = true
    type = timestamptz
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "mcp_grant_client_id_fkey" {
    columns     = [column.client_id]
    ref_columns = [table.mcp_client.column.id]
    on_delete   = CASCADE
  }
  foreign_key "mcp_grant_account_id_fkey" {
    columns     = [column.account_id]
    ref_columns = [table.account.column.id]
    on_delete   = CASCADE
  }

  index "mcp_grant_code_hash_key" {
    unique  = true
    columns = [column.code_hash]
  }
  index "mcp_grant_access_hash_key" {
    unique  = true
    columns = [column.access_hash]
  }
  index "mcp_grant_refresh_hash_key" {
    unique  = true
    columns = [column.refresh_hash]
  }
  index "mcp_grant_account_id_idx" {
    columns = [column.account_id]
  }
}

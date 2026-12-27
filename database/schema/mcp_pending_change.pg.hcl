# Changes an AI client prepared and its admin has not agreed to yet. Saving one
# deletes its row, so it runs at most once.
table "mcp_pending_change" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "account_id" {
    null = false
    type = uuid
  }
  column "data" {
    null = false
    type = jsonb
  }
  column "expires_at" {
    null = false
    type = timestamptz
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "mcp_pending_change_account_id_fkey" {
    columns     = [column.account_id]
    ref_columns = [table.account.column.id]
    on_delete   = CASCADE
  }

  index "mcp_pending_change_account_id_idx" {
    columns = [column.account_id]
  }
  index "mcp_pending_change_expires_at_idx" {
    columns = [column.expires_at]
  }
}

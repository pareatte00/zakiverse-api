# What a player did with a message. There is no row until they read it.
table "user_inbox_message" {
  schema = schema.public

  column "user_id" {
    null = false
    type = uuid
  }
  column "message_id" {
    null = false
    type = uuid
  }
  column "read_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }
  column "claimed_at" {
    null = true
    type = timestamptz
  }

  primary_key {
    columns = [column.user_id, column.message_id]
  }

  foreign_key "user_inbox_message_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "user_inbox_message_message_id_fkey" {
    columns     = [column.message_id]
    ref_columns = [table.inbox_message.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "user_inbox_message_message_id_idx" {
    columns = [column.message_id]
  }
}

# News, a gift, or packs that just opened. user_id is NULL when it is for everybody.
table "inbox_message" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "user_id" {
    null = true
    type = uuid
  }
  column "title" {
    null = false
    type = character_varying(80)
  }
  column "body" {
    null    = false
    type    = text
    default = ""
  }
  column "coin" {
    null    = false
    type    = integer
    default = 0
  }
  column "echo_ticket" {
    null    = false
    type    = integer
    default = 0
  }
  # The packs that opened, for a message about new packs.
  column "pack_ids" {
    null    = false
    type    = jsonb
    default = "[]"
  }
  # A gift cannot be claimed after this. NULL stays.
  column "expires_at" {
    null = true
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

  foreign_key "inbox_message_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "inbox_message_user_id_idx" {
    columns = [column.user_id]
  }

  check "inbox_message_gift_check" {
    expr = "coin >= 0 AND echo_ticket >= 0"
  }
}

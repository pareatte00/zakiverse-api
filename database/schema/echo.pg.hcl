# One opened pack. Until it expires, other players may pick one of its cards at
# random. The game opens a few itself every day: those have daily_on and daily_slot,
# their number that day, and no user_id.
table "echo" {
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
  column "pack_id" {
    null = false
    type = uuid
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

  column "daily_on" {
    null = true
    type = date
  }
  column "daily_slot" {
    null = true
    type = integer
  }
  column "is_big_pull" {
    null    = false
    type    = boolean
    default = false
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "echo_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "echo_pack_id_fkey" {
    columns     = [column.pack_id]
    ref_columns = [table.pack.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  unique "echo_daily_on_daily_slot_unique" {
    columns = [column.daily_on, column.daily_slot]
  }

  index "echo_user_id_idx" {
    columns = [column.user_id]
  }

  index "echo_expires_at_idx" {
    columns = [column.expires_at]
  }
}

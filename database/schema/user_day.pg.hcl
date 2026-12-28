# One row for each game day a player came by.
table "user_day" {
  schema = schema.public

  column "user_id" {
    null = false
    type = uuid
  }
  column "day" {
    null = false
    type = date
  }
  # When they took the daily reward, NULL if they did not.
  column "checked_in_at" {
    null = true
    type = timestamptz
  }

  primary_key {
    columns = [column.user_id, column.day]
  }

  foreign_key "user_day_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }
}

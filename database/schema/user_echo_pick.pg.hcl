# picked_on is the game day, for the daily mission.
table "user_echo_pick" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "user_id" {
    null = false
    type = uuid
  }
  column "echo_id" {
    null = false
    type = uuid
  }
  column "card_id" {
    null = false
    type = uuid
  }
  column "picked_on" {
    null = false
    type = date
  }
  # Which of the face-down cards was tapped, from 0. NULL for picks from before this was kept.
  column "spot" {
    null = true
    type = integer
  }
  # The player did not have the card yet.
  column "is_new" {
    null    = false
    type    = boolean
    default = false
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "user_echo_pick_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "user_echo_pick_echo_id_fkey" {
    columns     = [column.echo_id]
    ref_columns = [table.echo.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "user_echo_pick_card_id_fkey" {
    columns     = [column.card_id]
    ref_columns = [table.card.column.id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  index "user_echo_pick_echo_id_idx" {
    columns = [column.echo_id]
  }

  index "user_echo_pick_user_id_picked_on_idx" {
    columns = [column.user_id, column.picked_on]
  }

  unique "user_echo_pick_user_id_echo_id_unique" {
    columns = [column.user_id, column.echo_id]
  }
}

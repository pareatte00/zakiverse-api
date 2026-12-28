table "echo_card" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "echo_id" {
    null = false
    type = uuid
  }
  column "card_id" {
    null = false
    type = uuid
  }
  column "position" {
    null = false
    type = integer
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "echo_card_echo_id_fkey" {
    columns     = [column.echo_id]
    ref_columns = [table.echo.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "echo_card_card_id_fkey" {
    columns     = [column.card_id]
    ref_columns = [table.card.column.id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  unique "echo_card_echo_id_position_unique" {
    columns = [column.echo_id, column.position]
  }

  index "echo_card_card_id_idx" {
    columns = [column.card_id]
  }
}

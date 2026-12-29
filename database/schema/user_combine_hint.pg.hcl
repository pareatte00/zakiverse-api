# A card of a set that a player paid to know.
table "user_combine_hint" {
  schema = schema.public

  column "user_id" {
    null = false
    type = uuid
  }
  column "set_card_id" {
    null = false
    type = uuid
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.user_id, column.set_card_id]
  }

  foreign_key "user_combine_hint_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "user_combine_hint_set_card_id_fkey" {
    columns     = [column.set_card_id]
    ref_columns = [table.combine_set_card.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "user_combine_hint_set_card_id_idx" {
    columns = [column.set_card_id]
  }
}

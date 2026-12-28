table "user_card" {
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
  column "card_id" {
    null = false
    type = uuid
  }
  column "level" {
    null    = false
    type    = integer
    default = 1
  }
  column "obtained_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }
  // The coins for reaching the top level were taken.
  column "prize_claimed_at" {
    null = true
    type = timestamptz
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "user_card_card_id_fkey" {
    columns     = [column.card_id]
    ref_columns = [table.card.column.id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  foreign_key "user_card_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "user_card_card_id_idx" {
    columns = [column.card_id]
  }

  index "user_card_user_id_idx" {
    columns = [column.user_id]
  }

  check "user_card_level_check" {
    expr = "((level >= 1) AND (level <= 5))"
  }

  unique "user_card_user_id_card_id_unique" {
    columns = [column.user_id, column.card_id]
  }
}

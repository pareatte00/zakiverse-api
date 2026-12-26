table "user_pull_history" {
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
  column "pack_id" {
    null = false
    type = uuid
  }
  column "card_id" {
    null = false
    type = uuid
  }
  column "rarity" {
    null = false
    type = enum.card_rarity
  }
  column "is_pity" {
    null    = false
    type    = boolean
    default = false
  }
  column "is_featured" {
    null    = false
    type    = boolean
    default = false
  }
  column "is_new" {
    null    = false
    type    = boolean
    default = false
  }
  column "pulled_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "user_pull_history_card_id_fkey" {
    columns     = [column.card_id]
    ref_columns = [table.card.column.id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  foreign_key "user_pull_history_pack_id_fkey" {
    columns     = [column.pack_id]
    ref_columns = [table.pack.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "user_pull_history_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "user_pull_history_user_id_idx" {
    columns = [column.user_id]
  }

  index "user_pull_history_user_id_pack_id_idx" {
    columns = [column.user_id, column.pack_id]
  }
}

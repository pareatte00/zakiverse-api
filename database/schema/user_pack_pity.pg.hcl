table "user_pack_pity" {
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
  column "rarity" {
    null = false
    type = enum.card_rarity
  }
  column "counter" {
    null    = false
    type    = integer
    default = 0
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "user_pack_pity_pack_id_fkey" {
    columns     = [column.pack_id]
    ref_columns = [table.pack.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "user_pack_pity_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "user_pack_pity_user_id_pack_id_idx" {
    columns = [column.user_id, column.pack_id]
  }

  unique "user_pack_pity_user_id_pack_id_rarity_unique" {
    columns = [column.user_id, column.pack_id, column.rarity]
  }
}

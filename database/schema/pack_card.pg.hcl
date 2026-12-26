table "pack_card" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "pack_id" {
    null = false
    type = uuid
  }
  column "card_id" {
    null = false
    type = uuid
  }
  column "weight" {
    null    = false
    type    = double_precision
    default = 1
  }
  column "is_featured" {
    null    = false
    type    = boolean
    default = false
  }
  column "featured_rate" {
    null = true
    type = double_precision
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "pack_card_card_id_fkey" {
    columns     = [column.card_id]
    ref_columns = [table.card.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "pack_card_pack_id_fkey" {
    columns     = [column.pack_id]
    ref_columns = [table.pack.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "pack_card_card_id_idx" {
    columns = [column.card_id]
  }

  index "pack_card_pack_id_idx" {
    columns = [column.pack_id]
  }

  unique "pack_card_pack_id_card_id_unique" {
    columns = [column.pack_id, column.card_id]
  }
}

# One card of a set. Every other version of the character counts too, except
# event cards.
table "combine_set_card" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "set_id" {
    null = false
    type = uuid
  }
  column "card_id" {
    null = false
    type = uuid
  }
  # The order in which hints name them.
  column "sort" {
    null    = false
    type    = integer
    default = 0
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "combine_set_card_set_id_fkey" {
    columns     = [column.set_id]
    ref_columns = [table.combine_set.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "combine_set_card_card_id_fkey" {
    columns     = [column.card_id]
    ref_columns = [table.card.column.id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  index "combine_set_card_card_id_idx" {
    columns = [column.card_id]
  }

  unique "combine_set_card_set_id_card_id_unique" {
    columns = [column.set_id, column.card_id]
  }
}

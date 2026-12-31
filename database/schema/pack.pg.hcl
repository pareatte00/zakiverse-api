table "pack" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "code" {
    null    = false
    type    = character_varying(20)
    default = ""
  }
  column "name" {
    null = false
    type = character_varying(100)
  }
  column "description" {
    null    = false
    type    = text
    default = ""
  }
  column "image" {
    null = false
    type = character_varying(500)
  }
  column "name_image" {
    null = true
    type = character_varying(500)
  }
  column "cards_per_pull" {
    null    = false
    type    = integer
    default = 5
  }
  column "sort_order" {
    null    = false
    type    = integer
    default = 0
  }
  column "config" {
    null    = false
    type    = jsonb
    default = "{}"
  }
  column "pool_id" {
    null = true
    type = uuid
  }
  column "rotation_order" {
    null = true
    type = integer
  }
  column "last_pool_activated_at" {
    null = true
    type = timestamptz
  }
  # When players were told it opened. NULL while it is closed.
  column "announced_at" {
    null = true
    type = timestamptz
  }
  # When it opened for the very first time. Players see its intro only then.
  column "first_announced_at" {
    null = true
    type = timestamptz
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }
  column "updated_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "pack_pool_id_fkey" {
    columns     = [column.pool_id]
    ref_columns = [table.pack_pool.column.id]
    on_update   = NO_ACTION
    on_delete   = SET_NULL
  }

  index "pack_pool_id_idx" {
    columns = [column.pool_id]
  }

  index "pack_sort_order_idx" {
    columns = [column.sort_order]
  }

  unique "pack_code_unique" {
    columns = [column.code]
  }
}

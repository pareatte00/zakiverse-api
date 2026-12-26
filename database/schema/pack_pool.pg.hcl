table "pack_pool" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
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
    null = true
    type = character_varying(500)
  }
  column "banner_type" {
    null    = false
    type    = enum.banner_type
    default = "standard"
  }
  column "sort_order" {
    null    = false
    type    = integer
    default = 0
  }
  column "is_active" {
    null    = false
    type    = boolean
    default = false
  }
  column "open_at" {
    null = true
    type = timestamptz
  }
  column "close_at" {
    null = true
    type = timestamptz
  }
  column "active_count" {
    null    = false
    type    = integer
    default = 1
  }
  column "rotation_type" {
    null    = false
    type    = enum.rotation_type
    default = "none"
  }
  column "rotation_day" {
    null = true
    type = integer
  }
  column "rotation_interval" {
    null    = false
    type    = integer
    default = 1
  }
  column "rotation_hour" {
    null    = false
    type    = integer
    default = 0
  }
  column "rotation_order_mode" {
    null    = false
    type    = enum.rotation_order_mode
    default = "auto"
  }
  column "next_rotation_at" {
    null = true
    type = timestamptz
  }
  column "last_rotated_at" {
    null = true
    type = timestamptz
  }
  column "preview_days" {
    null    = false
    type    = integer
    default = 0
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

  index "pack_pool_banner_type_idx" {
    columns = [column.banner_type]
  }

  index "pack_pool_is_active_idx" {
    columns = [column.is_active]
  }

  index "pack_pool_next_rotation_at_idx" {
    columns = [column.next_rotation_at]
  }

  index "pack_pool_open_at_idx" {
    columns = [column.open_at]
  }

  index "pack_pool_sort_order_idx" {
    columns = [column.sort_order]
  }
}

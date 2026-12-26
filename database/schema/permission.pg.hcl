table "permission" {
  schema = schema.public

  column "key" {
    null = false
    type = character_varying(255)
  }
  column "method" {
    null = false
    type = character_varying(16)
  }
  column "path" {
    null = false
    type = character_varying(255)
  }
  column "description" {
    null = true
    type = text
  }
  column "supports_owner_scope" {
    null    = false
    type    = boolean
    default = false
  }
  column "registered_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }
  column "last_seen_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.key]
  }

  index "permission_method_path_idx" {
    columns = [column.method, column.path]
  }
}

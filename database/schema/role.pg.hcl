table "role" {
  schema = schema.public

  column "slug" {
    null = false
    type = character_varying(64)
  }
  column "name" {
    null = false
    type = character_varying(128)
  }
  column "description" {
    null    = false
    type    = text
    default = ""
  }
  column "is_builtin" {
    null    = false
    type    = boolean
    default = false
  }
  column "is_super" {
    null    = false
    type    = boolean
    default = false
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
    columns = [column.slug]
  }
}

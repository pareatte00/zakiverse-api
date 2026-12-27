table "card_tag" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "name" {
    null = false
    type = character_varying(50)
  }
  column "event" {
    null = true
    type = enum.card_event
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

  index "card_tag_name_uniq" {
    unique = true
    on {
      expr = "lower((name)::text)"
    }
  }
}

table "anime" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "mal_id" {
    null = false
    type = integer
  }
  column "title" {
    null = false
    type = character_varying(255)
  }
  column "synopsis" {
    null    = false
    type    = text
    default = ""
  }
  column "cover_image" {
    null = true
    type = character_varying(500)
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

  unique "anime_mal_id_unique" {
    columns = [column.mal_id]
  }
}

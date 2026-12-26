table "card" {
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
  column "anime_id" {
    null = false
    type = uuid
  }
  column "rarity" {
    null = false
    type = enum.card_rarity
  }
  column "name" {
    null = false
    type = character_varying(100)
  }
  column "image" {
    null = false
    type = character_varying(500)
  }
  column "config" {
    null    = false
    type    = jsonb
    default = "{}"
  }
  column "tag_id" {
    null = false
    type = uuid
  }
  column "favorite" {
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

  foreign_key "card_anime_id_fkey" {
    columns     = [column.anime_id]
    ref_columns = [table.anime.column.id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  foreign_key "card_tag_id_fkey" {
    columns     = [column.tag_id]
    ref_columns = [table.card_tag.column.id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  index "card_anime_id_idx" {
    columns = [column.anime_id]
  }

  index "card_mal_id_tag_id_uniq" {
    unique  = true
    columns = [column.mal_id, column.tag_id]
  }

  index "card_rarity_idx" {
    columns = [column.rarity]
  }
}

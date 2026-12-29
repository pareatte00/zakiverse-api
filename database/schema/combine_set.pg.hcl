# Cards that belong together. Finding exactly its cards does the challenge with
# its code. The rows are not in this public repository: they are the answers.
table "combine_set" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "code" {
    null = false
    type = character_varying(64)
  }
  column "title" {
    null = false
    type = character_varying(100)
  }
  # frame, cover or picture. Empty for one that only gives its title.
  column "gives" {
    null    = false
    type    = character_varying(20)
    default = ""
  }
  column "sort" {
    null    = false
    type    = integer
    default = 0
  }
  # Off until its art is drawn.
  column "is_active" {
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
    columns = [column.id]
  }

  unique "combine_set_code_unique" {
    columns = [column.code]
  }

  check "combine_set_gives_check" {
    expr = "gives IN ('', 'frame', 'cover', 'picture')"
  }
}

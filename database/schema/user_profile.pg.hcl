table "user_profile" {
  schema = schema.public

  column "user_id" {
    null = false
    type = uuid
  }
  column "bio" {
    null    = false
    type    = text
    default = ""
  }
  column "showcase_cards" {
    null    = false
    type    = jsonb
    default = "[]"
  }
  # card:<id>, or the code of one that a challenge gives. NULL is their sign-in picture.
  column "picture" {
    null = true
    type = character_varying(100)
  }
  # card:<id>, pack:<id>, or the code of one that a challenge gives.
  column "cover" {
    null = true
    type = character_varying(100)
  }
  # A rarity, an event, or the code of one that a challenge gives.
  column "frame" {
    null = true
    type = character_varying(100)
  }
  # The code of a challenge the player has done.
  column "title" {
    null = true
    type = character_varying(64)
  }
  column "updated_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.user_id]
  }

  foreign_key "user_profile_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }
}

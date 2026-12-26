table "user_profile" {
  schema = schema.public

  column "user_id" {
    null = false
    type = uuid
  }
  column "display_name" {
    null = false
    type = character_varying(50)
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

  index "user_profile_display_name_uniq" {
    unique  = true
    columns = [column.display_name]
  }
}

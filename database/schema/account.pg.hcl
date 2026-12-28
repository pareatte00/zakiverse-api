table "account" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "firebase_uid" {
    null = false
    type = character_varying(128)
  }
  # NULL for accounts that sign in with Google.
  column "discord_id" {
    null = true
    type = character_varying(255)
  }
  column "username" {
    null = false
    type = character_varying(50)
  }
  # False while the name is one we made up.
  column "is_name_chosen" {
    null    = false
    type    = boolean
    default = false
  }
  column "email" {
    null = false
    type = character_varying(255)
  }
  column "role" {
    null    = false
    type    = character_varying(64)
    default = "player"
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

  foreign_key "account_role_fkey" {
    columns     = [column.role]
    ref_columns = [table.role.column.slug]
    on_update   = CASCADE
    on_delete   = RESTRICT
  }

  index "account_role_idx" {
    columns = [column.role]
  }

  unique "account_discord_id_unique" {
    columns = [column.discord_id]
  }

  unique "account_firebase_uid_unique" {
    columns = [column.firebase_uid]
  }

  unique "account_email_unique" {
    columns = [column.email]
  }

  unique "account_username_unique" {
    columns = [column.username]
  }
}

# A browser or phone that asked for notifications.
table "push_subscription" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "user_id" {
    null = false
    type = uuid
  }
  # Where the browser's own push service takes messages for it.
  column "endpoint" {
    null = false
    type = character_varying(1000)
  }
  column "p256dh" {
    null = false
    type = character_varying(200)
  }
  column "auth" {
    null = false
    type = character_varying(100)
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "push_subscription_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "push_subscription_user_id_idx" {
    columns = [column.user_id]
  }

  unique "push_subscription_endpoint_unique" {
    columns = [column.endpoint]
  }
}

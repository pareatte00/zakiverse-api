# A challenge a player has done. claimed_at is NULL until its reward is taken.
table "user_challenge" {
  schema = schema.public

  column "user_id" {
    null = false
    type = uuid
  }
  column "code" {
    null = false
    type = character_varying(64)
  }
  column "earned_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }
  column "claimed_at" {
    null = true
    type = timestamptz
  }

  primary_key {
    columns = [column.user_id, column.code]
  }

  foreign_key "user_challenge_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }
}

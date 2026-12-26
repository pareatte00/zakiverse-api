table "user_balance" {
  schema = schema.public

  column "user_id" {
    null = false
    type = uuid
  }
  column "coin" {
    null    = false
    type    = integer
    default = 0
  }
  column "updated_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.user_id]
  }

  foreign_key "user_balance_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }
}

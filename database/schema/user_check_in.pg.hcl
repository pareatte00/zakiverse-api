table "user_check_in" {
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
  column "plan_id" {
    null = false
    type = uuid
  }
  column "claim_count" {
    null    = false
    type    = integer
    default = 0
  }
  column "streak" {
    null    = false
    type    = integer
    default = 0
  }
  column "last_claimed" {
    null = true
    type = timestamptz
  }
  column "reset_at" {
    null = true
    type = timestamptz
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

  foreign_key "user_check_in_plan_id_fkey" {
    columns     = [column.plan_id]
    ref_columns = [table.check_in_plan.column.id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  foreign_key "user_check_in_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "user_check_in_user_id_idx" {
    columns = [column.user_id]
  }

  unique "user_check_in_user_id_plan_id_unique" {
    columns = [column.user_id, column.plan_id]
  }
}

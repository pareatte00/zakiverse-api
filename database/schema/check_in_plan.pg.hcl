table "check_in_plan" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "code" {
    null = false
    type = character_varying(50)
  }
  column "name" {
    null = false
    type = character_varying(100)
  }
  column "description" {
    null    = false
    type    = text
    default = ""
  }
  column "type" {
    null = false
    type = enum.check_in_type
  }
  column "interval" {
    null = false
    type = integer
  }
  column "max_claims" {
    null    = false
    type    = integer
    default = 0
  }
  column "rewards" {
    null = false
    type = jsonb
  }
  column "reset_policy" {
    null = false
    type = enum.check_in_reset_policy
  }
  column "is_active" {
    null    = false
    type    = boolean
    default = true
  }
  column "starts_at" {
    null = true
    type = timestamptz
  }
  column "ends_at" {
    null = true
    type = timestamptz
  }
  column "sort_order" {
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

  unique "check_in_plan_code_unique" {
    columns = [column.code]
  }
}

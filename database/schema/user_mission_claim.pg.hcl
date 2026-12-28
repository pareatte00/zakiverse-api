# A paid mission reward. claimed_on is the game day, so each pays once a day.
table "user_mission_claim" {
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
  column "mission" {
    null = false
    type = varchar(30)
  }
  column "claimed_on" {
    null = false
    type = date
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "user_mission_claim_user_id_fkey" {
    columns     = [column.user_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  unique "user_mission_claim_user_id_claimed_on_mission_unique" {
    columns = [column.user_id, column.claimed_on, column.mission]
  }
}

# One row for two players. It is a request until accepted_at is set, whoever asked.
table "friendship" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "requester_id" {
    null = false
    type = uuid
  }
  column "addressee_id" {
    null = false
    type = uuid
  }
  column "accepted_at" {
    null = true
    type = timestamptz
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "friendship_requester_id_fkey" {
    columns     = [column.requester_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  foreign_key "friendship_addressee_id_fkey" {
    columns     = [column.addressee_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  # The same two players cannot have a second row the other way around.
  index "friendship_pair_unique" {
    unique = true
    on {
      expr = "LEAST(requester_id, addressee_id)"
    }
    on {
      expr = "GREATEST(requester_id, addressee_id)"
    }
  }

  index "friendship_requester_id_idx" {
    columns = [column.requester_id]
  }

  index "friendship_addressee_id_idx" {
    columns = [column.addressee_id]
  }

  check "friendship_two_players_check" {
    expr = "requester_id <> addressee_id"
  }
}

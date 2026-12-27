# History of what admins changed. One row per saved admin call.
table "admin_change" {
  schema = schema.public

  column "id" {
    null    = false
    type    = uuid
    default = sql("uuidv7()")
  }
  column "account_id" {
    null = false
    type = uuid
  }
  column "method" {
    null = false
    type = character_varying(10)
  }
  # The route template, e.g. /v1/admin/card/:id.
  column "route" {
    null = false
    type = character_varying(200)
  }
  # The first path segment after /v1/admin/, e.g. card or pack-pool.
  column "resource" {
    null = false
    type = character_varying(50)
  }
  # No foreign key: the row outlives what it describes.
  column "resource_id" {
    null = true
    type = uuid
  }
  column "resource_name" {
    null    = false
    type    = text
    default = ""
  }
  column "request" {
    null    = false
    type    = jsonb
    default = "{}"
  }
  # An update keeps only the fields that differ. NULL before a create and after a delete.
  column "before" {
    null = true
    type = jsonb
  }
  column "after" {
    null = true
    type = jsonb
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "admin_change_account_id_fkey" {
    columns     = [column.account_id]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  index "admin_change_account_id_idx" {
    columns = [column.account_id]
  }
  index "admin_change_resource_resource_id_idx" {
    columns = [column.resource, column.resource_id]
  }
}

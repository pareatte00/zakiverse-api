table "role_permission" {
  schema = schema.public

  column "role_slug" {
    null = false
    type = character_varying(64)
  }
  column "permission_key" {
    null = false
    type = character_varying(255)
  }
  column "bypass_owner_scope" {
    null    = false
    type    = boolean
    default = false
  }
  column "granted_at" {
    null    = false
    type    = timestamptz
    default = sql("NOW()")
  }
  column "granted_by" {
    null = true
    type = uuid
  }

  primary_key {
    columns = [column.role_slug, column.permission_key]
  }

  foreign_key "role_permission_granted_by_fkey" {
    columns     = [column.granted_by]
    ref_columns = [table.account.column.id]
    on_update   = NO_ACTION
    on_delete   = SET_NULL
  }

  foreign_key "role_permission_permission_fkey" {
    columns     = [column.permission_key]
    ref_columns = [table.permission.column.key]
    on_update   = CASCADE
    on_delete   = CASCADE
  }

  foreign_key "role_permission_role_fkey" {
    columns     = [column.role_slug]
    ref_columns = [table.role.column.slug]
    on_update   = CASCADE
    on_delete   = CASCADE
  }
}

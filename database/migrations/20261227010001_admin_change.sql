-- Create "admin_change" table
CREATE TABLE "public"."admin_change" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "account_id" uuid NOT NULL,
  "method" character varying(10) NOT NULL,
  "route" character varying(200) NOT NULL,
  "resource" character varying(50) NOT NULL,
  "resource_id" uuid NULL,
  "resource_name" text NOT NULL DEFAULT '',
  "request" jsonb NOT NULL DEFAULT '{}',
  "before" jsonb NULL,
  "after" jsonb NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "admin_change_account_id_fkey" FOREIGN KEY ("account_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "admin_change_account_id_idx" to table: "admin_change"
CREATE INDEX "admin_change_account_id_idx" ON "public"."admin_change" ("account_id");
-- Create index "admin_change_resource_resource_id_idx" to table: "admin_change"
CREATE INDEX "admin_change_resource_resource_id_idx" ON "public"."admin_change" ("resource", "resource_id");
-- Create "mcp_pending_change" table
CREATE TABLE "public"."mcp_pending_change" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "account_id" uuid NOT NULL,
  "data" jsonb NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "mcp_pending_change_account_id_fkey" FOREIGN KEY ("account_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "mcp_pending_change_account_id_idx" to table: "mcp_pending_change"
CREATE INDEX "mcp_pending_change_account_id_idx" ON "public"."mcp_pending_change" ("account_id");
-- Create index "mcp_pending_change_expires_at_idx" to table: "mcp_pending_change"
CREATE INDEX "mcp_pending_change_expires_at_idx" ON "public"."mcp_pending_change" ("expires_at");

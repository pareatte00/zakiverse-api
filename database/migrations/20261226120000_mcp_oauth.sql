-- AI clients registered for the admin MCP server, and each admin's connection of
-- one. Codes and tokens are stored hashed.
CREATE TABLE "public"."mcp_client" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "name" text NOT NULL DEFAULT '',
  "redirect_uris" text[] NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "mcp_client_redirect_uris_check" CHECK (cardinality(redirect_uris) > 0)
);
CREATE TABLE "public"."mcp_grant" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "client_id" uuid NOT NULL,
  "account_id" uuid NULL,
  "redirect_uri" text NOT NULL,
  "code_challenge" text NOT NULL,
  "state" text NOT NULL DEFAULT '',
  "resource" text NOT NULL DEFAULT '',
  "request_expires_at" timestamptz NOT NULL,
  "code_hash" text NULL,
  "access_hash" text NULL,
  "access_expires_at" timestamptz NULL,
  "refresh_hash" text NULL,
  "refresh_expires_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "approved_at" timestamptz NULL,
  "last_used_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "mcp_grant_client_id_fkey" FOREIGN KEY ("client_id") REFERENCES "public"."mcp_client" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "mcp_grant_account_id_fkey" FOREIGN KEY ("account_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
CREATE UNIQUE INDEX "mcp_grant_code_hash_key" ON "public"."mcp_grant" ("code_hash");
CREATE UNIQUE INDEX "mcp_grant_access_hash_key" ON "public"."mcp_grant" ("access_hash");
CREATE UNIQUE INDEX "mcp_grant_refresh_hash_key" ON "public"."mcp_grant" ("refresh_hash");
CREATE INDEX "mcp_grant_account_id_idx" ON "public"."mcp_grant" ("account_id");

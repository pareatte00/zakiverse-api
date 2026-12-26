-- Converts the original schema in place. Everything is renamed or altered,
-- never dropped and recreated, so existing rows survive.

-- Roles and permissions.
CREATE TABLE "role" (
  "slug" character varying(64) NOT NULL,
  "name" character varying(128) NOT NULL,
  "description" text NOT NULL DEFAULT '',
  "is_builtin" boolean NOT NULL DEFAULT false,
  "is_super" boolean NOT NULL DEFAULT false,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("slug")
);
-- account.role references these, so they must exist before the conversion below.
INSERT INTO "role" ("slug", "name", "description", "is_builtin", "is_super") VALUES
  ('super_admin', 'Super Admin', 'Full system access. Cannot be deleted or renamed.', true, true),
  ('player', 'Player', 'Default role for newly registered accounts.', true, false);

ALTER TABLE "account" ALTER COLUMN "role" DROP DEFAULT;
ALTER TABLE "account" ALTER COLUMN "role" TYPE character varying(64)
  USING CASE "role"::text WHEN 'admin' THEN 'super_admin' ELSE 'player' END;
ALTER TABLE "account" ALTER COLUMN "role" SET DEFAULT 'player';
DROP TYPE "account_role";
ALTER TABLE "account" ADD CONSTRAINT "account_role_fkey" FOREIGN KEY ("role") REFERENCES "role" ("slug") ON UPDATE CASCADE ON DELETE RESTRICT;
CREATE INDEX "account_role_idx" ON "account" ("role");

CREATE TABLE "permission" (
  "key" character varying(255) NOT NULL,
  "method" character varying(16) NOT NULL,
  "path" character varying(255) NOT NULL,
  "description" text NULL,
  "supports_owner_scope" boolean NOT NULL DEFAULT false,
  "registered_at" timestamptz NOT NULL DEFAULT now(),
  "last_seen_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("key")
);
CREATE INDEX "permission_method_path_idx" ON "permission" ("method", "path");

CREATE TABLE "role_permission" (
  "role_slug" character varying(64) NOT NULL,
  "permission_key" character varying(255) NOT NULL,
  "bypass_owner_scope" boolean NOT NULL DEFAULT false,
  "granted_at" timestamptz NOT NULL DEFAULT now(),
  "granted_by" uuid NULL,
  PRIMARY KEY ("role_slug", "permission_key"),
  CONSTRAINT "role_permission_role_fkey" FOREIGN KEY ("role_slug") REFERENCES "role" ("slug") ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT "role_permission_permission_fkey" FOREIGN KEY ("permission_key") REFERENCES "permission" ("key") ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT "role_permission_granted_by_fkey" FOREIGN KEY ("granted_by") REFERENCES "account" ("id") ON DELETE SET NULL
);

-- Player-owned tables: user_* keyed by user_id.
ALTER TABLE "account_card" RENAME TO "user_card";
ALTER TABLE "account_pack_pity" RENAME TO "user_pack_pity";
ALTER TABLE "account_pull_history" RENAME TO "user_pull_history";
ALTER TABLE "account_balance" RENAME TO "user_balance";
ALTER TABLE "check_in_record" RENAME TO "user_check_in";
ALTER TABLE "profile" RENAME TO "user_profile";
ALTER TABLE "user_card" RENAME COLUMN "account_id" TO "user_id";
ALTER TABLE "user_pack_pity" RENAME COLUMN "account_id" TO "user_id";
ALTER TABLE "user_pull_history" RENAME COLUMN "account_id" TO "user_id";
ALTER TABLE "user_balance" RENAME COLUMN "account_id" TO "user_id";
ALTER TABLE "user_check_in" RENAME COLUMN "account_id" TO "user_id";
ALTER TABLE "user_profile" RENAME COLUMN "account_id" TO "user_id";

-- Constraint and index names. Primary keys, uniques and foreign keys keep the
-- old table's name after a rename, so they are rebuilt from the catalog:
-- <table>_pkey, <table>_<columns>_unique, <table>_<columns>_fkey.
DO $$
DECLARE r record; want text;
BEGIN
  FOR r IN
    SELECT c.conrelid::regclass AS tbl, t.relname, c.conname, c.contype,
           (SELECT string_agg(a.attname, '_' ORDER BY k.ord)
              FROM unnest(c.conkey) WITH ORDINALITY k(num, ord)
              JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.num) AS cols
    FROM pg_constraint c JOIN pg_class t ON t.oid = c.conrelid
    WHERE c.connamespace = 'public'::regnamespace AND c.contype IN ('p', 'u', 'f')
      AND t.relname NOT IN ('role', 'permission', 'role_permission')
      AND t.relname NOT LIKE 'atlas%'
  LOOP
    want := CASE r.contype WHEN 'p' THEN r.relname || '_pkey'
                           WHEN 'u' THEN r.relname || '_' || r.cols || '_unique'
                           ELSE r.relname || '_' || r.cols || '_fkey' END;
    IF want <> r.conname THEN
      EXECUTE format('ALTER TABLE %s RENAME CONSTRAINT %I TO %I', r.tbl, r.conname, want);
    END IF;
  END LOOP;
END $$;
ALTER TABLE "user_card" RENAME CONSTRAINT "account_card_level_check" TO "user_card_level_check";

ALTER INDEX "idx_pack_pool_is_active" RENAME TO "pack_pool_is_active_idx";
ALTER INDEX "idx_pack_pool_open_at" RENAME TO "pack_pool_open_at_idx";
ALTER INDEX "idx_pack_pool_banner_type" RENAME TO "pack_pool_banner_type_idx";
ALTER INDEX "idx_pack_pool_sort_order" RENAME TO "pack_pool_sort_order_idx";
ALTER INDEX "idx_pack_pool_next_rotation" RENAME TO "pack_pool_next_rotation_at_idx";
ALTER INDEX "idx_card_tag_name" RENAME TO "card_tag_name_uniq";
ALTER INDEX "idx_card_anime_id" RENAME TO "card_anime_id_idx";
ALTER INDEX "idx_card_rarity" RENAME TO "card_rarity_idx";
ALTER INDEX "idx_card_mal_id_tag_id" RENAME TO "card_mal_id_tag_id_uniq";
ALTER INDEX "idx_account_card_account_id" RENAME TO "user_card_user_id_idx";
ALTER INDEX "idx_account_card_card_id" RENAME TO "user_card_card_id_idx";
ALTER INDEX "idx_pack_card_pack_id" RENAME TO "pack_card_pack_id_idx";
ALTER INDEX "idx_pack_card_card_id" RENAME TO "pack_card_card_id_idx";
ALTER INDEX "idx_pack_pool_id" RENAME TO "pack_pool_id_idx";
ALTER INDEX "idx_pack_sort_order" RENAME TO "pack_sort_order_idx";
ALTER INDEX "idx_account_pack_pity_account_pack" RENAME TO "user_pack_pity_user_id_pack_id_idx";
ALTER INDEX "idx_pull_history_account" RENAME TO "user_pull_history_user_id_idx";
ALTER INDEX "idx_pull_history_account_pack" RENAME TO "user_pull_history_user_id_pack_id_idx";
ALTER INDEX "idx_check_in_record_account" RENAME TO "user_check_in_user_id_idx";
ALTER INDEX "idx_profile_display_name" RENAME TO "user_profile_display_name_uniq";

-- Deleting an account takes its player-owned rows with it.
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['user_card','user_pack_pity','user_pull_history','user_balance','user_check_in','user_profile'] LOOP
    EXECUTE format('ALTER TABLE %I DROP CONSTRAINT %I, ADD CONSTRAINT %I FOREIGN KEY (user_id) REFERENCES account (id) ON DELETE CASCADE',
      t, t || '_user_id_fkey', t || '_user_id_fkey');
  END LOOP;
END $$;

-- Informational text is NOT NULL DEFAULT ''; '' is the one canonical "empty".
UPDATE "pack_pool" SET "description" = '' WHERE "description" IS NULL;
UPDATE "pack" SET "description" = '' WHERE "description" IS NULL;
UPDATE "anime" SET "synopsis" = '' WHERE "synopsis" IS NULL;
UPDATE "check_in_plan" SET "description" = '' WHERE "description" IS NULL;
UPDATE "user_profile" SET "bio" = '' WHERE "bio" IS NULL;
ALTER TABLE "pack_pool" ALTER COLUMN "description" SET DEFAULT '', ALTER COLUMN "description" SET NOT NULL;
ALTER TABLE "pack" ALTER COLUMN "description" SET DEFAULT '', ALTER COLUMN "description" SET NOT NULL;
ALTER TABLE "anime" ALTER COLUMN "synopsis" SET DEFAULT '', ALTER COLUMN "synopsis" SET NOT NULL;
ALTER TABLE "check_in_plan" ALTER COLUMN "description" SET DEFAULT '', ALTER COLUMN "description" SET NOT NULL;
ALTER TABLE "user_profile" ALTER COLUMN "bio" SET DEFAULT '', ALTER COLUMN "bio" SET NOT NULL;

-- Time-ordered ids for new rows; existing ids are untouched.
DO $$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['account','pack_pool','anime','card_tag','card','user_card','pack','pack_card','user_pack_pity','user_pull_history','check_in_plan','user_check_in'] LOOP
    EXECUTE format('ALTER TABLE %I ALTER COLUMN id SET DEFAULT uuidv7()', t);
  END LOOP;
END $$;

-- Same value as before (1.0), written the way the schema files declare it.
ALTER TABLE "pack_card" ALTER COLUMN "weight" SET DEFAULT 1;

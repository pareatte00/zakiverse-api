-- Modify "pack" table
ALTER TABLE "public"."pack" ADD COLUMN "first_announced_at" timestamptz NULL;
-- Players know the packs that were open before, so those are not brand new
UPDATE "public"."pack" SET "first_announced_at" = COALESCE("announced_at", NOW())
WHERE "announced_at" IS NOT NULL
  OR EXISTS (SELECT 1 FROM "public"."inbox_message" m WHERE m."pack_ids" ? "pack"."id"::text)
  OR EXISTS (SELECT 1 FROM "public"."user_pull_history" h WHERE h."pack_id" = "pack"."id");

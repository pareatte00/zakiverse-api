-- Modify "echo" table
ALTER TABLE "public"."echo" ALTER COLUMN "user_id" DROP NOT NULL, ADD COLUMN "daily_on" date NULL, ADD COLUMN "is_big_pull" boolean NOT NULL DEFAULT false, ADD CONSTRAINT "echo_daily_on_unique" UNIQUE ("daily_on");
-- Until now only packs with a very rare card were shared
UPDATE "echo" SET "is_big_pull" = true;

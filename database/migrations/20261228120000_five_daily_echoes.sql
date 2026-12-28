-- Modify "echo" table
ALTER TABLE "public"."echo" ADD COLUMN "daily_slot" integer NULL;
-- The only daily echo of each day until now was the first one
UPDATE "echo" SET "daily_slot" = 0 WHERE "daily_on" IS NOT NULL;
-- Modify "echo" table
ALTER TABLE "public"."echo" DROP CONSTRAINT "echo_daily_on_unique", ADD CONSTRAINT "echo_daily_on_daily_slot_unique" UNIQUE ("daily_on", "daily_slot");

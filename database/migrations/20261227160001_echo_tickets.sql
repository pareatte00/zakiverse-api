-- Modify "user_balance" table
ALTER TABLE "public"."user_balance" ADD COLUMN "echo_ticket" integer NOT NULL DEFAULT 0, ADD COLUMN "echo_ticket_day" date NULL;
-- Modify "user_echo_pick" table
ALTER TABLE "public"."user_echo_pick" DROP CONSTRAINT "user_echo_pick_user_id_picked_on_unique";
-- Create index "user_echo_pick_user_id_picked_on_idx" to table: "user_echo_pick"
CREATE INDEX "user_echo_pick_user_id_picked_on_idx" ON "public"."user_echo_pick" ("user_id", "picked_on");
-- Days 4 and 7 of the daily coins give an Echo ticket too
UPDATE "check_in_plan" SET "rewards" = jsonb_set(jsonb_set("rewards", '{3,echo_ticket}', '1'), '{6,echo_ticket}', '1'), "updated_at" = NOW() WHERE "code" = 'DAILY';

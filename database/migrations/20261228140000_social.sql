-- Modify "account" table
ALTER TABLE "public"."account" ADD COLUMN "is_name_chosen" boolean NOT NULL DEFAULT false;
-- Modify "pack" table
ALTER TABLE "public"."pack" ADD COLUMN "announced_at" timestamptz NULL;
-- Packs that are open already are no news. The scheduler clears the ones that are closed
UPDATE "pack" SET "announced_at" = NOW();
-- Modify "user_echo_pick" table
ALTER TABLE "public"."user_echo_pick" ADD COLUMN "spot" integer NULL, ADD COLUMN "is_new" boolean NOT NULL DEFAULT false;
-- A display name becomes the one name of the player, unless somebody else goes by it
UPDATE "account" SET "username" = p."display_name", "is_name_chosen" = true FROM "user_profile" p
  WHERE p."user_id" = "account"."id" AND NOT EXISTS (SELECT 1 FROM "account" o WHERE o."id" <> p."user_id" AND LOWER(o."username") = LOWER(p."display_name"));
-- Discord names are real names
UPDATE "account" SET "is_name_chosen" = true WHERE "discord_id" IS NOT NULL;
-- Modify "user_profile" table
ALTER TABLE "public"."user_profile" DROP COLUMN "display_name", ADD COLUMN "picture" character varying(100) NULL, ADD COLUMN "cover" character varying(100) NULL, ADD COLUMN "frame" character varying(100) NULL, ADD COLUMN "title" character varying(64) NULL;
-- Create "inbox_message" table
CREATE TABLE "public"."inbox_message" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "user_id" uuid NULL,
  "title" character varying(80) NOT NULL,
  "body" text NOT NULL DEFAULT '',
  "coin" integer NOT NULL DEFAULT 0,
  "echo_ticket" integer NOT NULL DEFAULT 0,
  "pack_ids" jsonb NOT NULL DEFAULT '[]',
  "expires_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "inbox_message_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "inbox_message_gift_check" CHECK ((coin >= 0) AND (echo_ticket >= 0))
);
-- Create index "inbox_message_user_id_idx" to table: "inbox_message"
CREATE INDEX "inbox_message_user_id_idx" ON "public"."inbox_message" ("user_id");
-- Create "push_subscription" table
CREATE TABLE "public"."push_subscription" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "user_id" uuid NOT NULL,
  "endpoint" character varying(1000) NOT NULL,
  "p256dh" character varying(200) NOT NULL,
  "auth" character varying(100) NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "push_subscription_endpoint_unique" UNIQUE ("endpoint"),
  CONSTRAINT "push_subscription_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "push_subscription_user_id_idx" to table: "push_subscription"
CREATE INDEX "push_subscription_user_id_idx" ON "public"."push_subscription" ("user_id");
-- Create "user_challenge" table
CREATE TABLE "public"."user_challenge" (
  "user_id" uuid NOT NULL,
  "code" character varying(64) NOT NULL,
  "earned_at" timestamptz NOT NULL DEFAULT now(),
  "claimed_at" timestamptz NULL,
  PRIMARY KEY ("user_id", "code"),
  CONSTRAINT "user_challenge_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create "user_day" table
CREATE TABLE "public"."user_day" (
  "user_id" uuid NOT NULL,
  "day" date NOT NULL,
  "checked_in_at" timestamptz NULL,
  PRIMARY KEY ("user_id", "day"),
  CONSTRAINT "user_day_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create "user_inbox_message" table
CREATE TABLE "public"."user_inbox_message" (
  "user_id" uuid NOT NULL,
  "message_id" uuid NOT NULL,
  "read_at" timestamptz NOT NULL DEFAULT now(),
  "claimed_at" timestamptz NULL,
  PRIMARY KEY ("user_id", "message_id"),
  CONSTRAINT "user_inbox_message_message_id_fkey" FOREIGN KEY ("message_id") REFERENCES "public"."inbox_message" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "user_inbox_message_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "user_inbox_message_message_id_idx" to table: "user_inbox_message"
CREATE INDEX "user_inbox_message_message_id_idx" ON "public"."user_inbox_message" ("message_id");
-- Days with a pack, a pick or a mission are days they came by. A game day starts at 8 PM in Thailand
INSERT INTO "user_day" ("user_id", "day")
  SELECT "user_id", (("pulled_at" AT TIME ZONE 'Asia/Bangkok') - INTERVAL '20 hours')::date FROM "user_pull_history"
  UNION SELECT "user_id", "picked_on" FROM "user_echo_pick"
  UNION SELECT "user_id", "claimed_on" FROM "user_mission_claim";

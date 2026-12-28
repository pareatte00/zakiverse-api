-- Create "echo" table
CREATE TABLE "public"."echo" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "user_id" uuid NOT NULL,
  "pack_id" uuid NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "echo_pack_id_fkey" FOREIGN KEY ("pack_id") REFERENCES "public"."pack" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "echo_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "echo_expires_at_idx" to table: "echo"
CREATE INDEX "echo_expires_at_idx" ON "public"."echo" ("expires_at");
-- Create index "echo_user_id_idx" to table: "echo"
CREATE INDEX "echo_user_id_idx" ON "public"."echo" ("user_id");
-- Create "echo_card" table
CREATE TABLE "public"."echo_card" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "echo_id" uuid NOT NULL,
  "card_id" uuid NOT NULL,
  "position" integer NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "echo_card_echo_id_position_unique" UNIQUE ("echo_id", "position"),
  CONSTRAINT "echo_card_card_id_fkey" FOREIGN KEY ("card_id") REFERENCES "public"."card" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "echo_card_echo_id_fkey" FOREIGN KEY ("echo_id") REFERENCES "public"."echo" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "echo_card_card_id_idx" to table: "echo_card"
CREATE INDEX "echo_card_card_id_idx" ON "public"."echo_card" ("card_id");
-- Create "user_echo_pick" table
CREATE TABLE "public"."user_echo_pick" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "user_id" uuid NOT NULL,
  "echo_id" uuid NOT NULL,
  "card_id" uuid NOT NULL,
  "picked_on" date NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "user_echo_pick_user_id_echo_id_unique" UNIQUE ("user_id", "echo_id"),
  CONSTRAINT "user_echo_pick_user_id_picked_on_unique" UNIQUE ("user_id", "picked_on"),
  CONSTRAINT "user_echo_pick_card_id_fkey" FOREIGN KEY ("card_id") REFERENCES "public"."card" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "user_echo_pick_echo_id_fkey" FOREIGN KEY ("echo_id") REFERENCES "public"."echo" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "user_echo_pick_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "user_echo_pick_echo_id_idx" to table: "user_echo_pick"
CREATE INDEX "user_echo_pick_echo_id_idx" ON "public"."user_echo_pick" ("echo_id");
-- Create "user_mission_claim" table
CREATE TABLE "public"."user_mission_claim" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "user_id" uuid NOT NULL,
  "mission" character varying(30) NOT NULL,
  "claimed_on" date NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "user_mission_claim_user_id_claimed_on_mission_unique" UNIQUE ("user_id", "claimed_on", "mission"),
  CONSTRAINT "user_mission_claim_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

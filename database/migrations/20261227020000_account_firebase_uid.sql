-- Accounts sign in through Firebase; Google ones have no Discord ID.
ALTER TABLE "public"."account" ALTER COLUMN "discord_id" DROP NOT NULL, ADD COLUMN "firebase_uid" character varying(128) NULL;
-- The same UID the API derives from a Discord ID (firebaseUIDFromDiscordID).
UPDATE "public"."account" SET "firebase_uid" = 'dc_' || left(encode(sha256(convert_to('discord:' || "discord_id", 'UTF8')), 'hex'), 26);
ALTER TABLE "public"."account" ALTER COLUMN "firebase_uid" SET NOT NULL, ADD CONSTRAINT "account_firebase_uid_unique" UNIQUE ("firebase_uid");

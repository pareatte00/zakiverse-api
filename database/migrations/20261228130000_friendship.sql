-- Create "friendship" table
CREATE TABLE "public"."friendship" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "requester_id" uuid NOT NULL,
  "addressee_id" uuid NOT NULL,
  "accepted_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "friendship_addressee_id_fkey" FOREIGN KEY ("addressee_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "friendship_requester_id_fkey" FOREIGN KEY ("requester_id") REFERENCES "public"."account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "friendship_two_players_check" CHECK (requester_id <> addressee_id)
);
-- Create index "friendship_addressee_id_idx" to table: "friendship"
CREATE INDEX "friendship_addressee_id_idx" ON "public"."friendship" ("addressee_id");
-- Create index "friendship_pair_unique" to table: "friendship"
CREATE UNIQUE INDEX "friendship_pair_unique" ON "public"."friendship" ((LEAST(requester_id, addressee_id)), (GREATEST(requester_id, addressee_id)));
-- Create index "friendship_requester_id_idx" to table: "friendship"
CREATE INDEX "friendship_requester_id_idx" ON "public"."friendship" ("requester_id");

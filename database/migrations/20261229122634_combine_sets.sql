-- Create "combine_set" table
CREATE TABLE "combine_set" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "code" character varying(64) NOT NULL,
  "title" character varying(100) NOT NULL,
  "gives" character varying(20) NOT NULL DEFAULT '',
  "sort" integer NOT NULL DEFAULT 0,
  "is_active" boolean NOT NULL DEFAULT false,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "combine_set_code_unique" UNIQUE ("code"),
  CONSTRAINT "combine_set_gives_check" CHECK ((gives)::text = ANY ((ARRAY[''::character varying, 'frame'::character varying, 'cover'::character varying, 'picture'::character varying])::text[]))
);
-- Create "combine_set_card" table
CREATE TABLE "combine_set_card" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "set_id" uuid NOT NULL,
  "card_id" uuid NOT NULL,
  "sort" integer NOT NULL DEFAULT 0,
  PRIMARY KEY ("id"),
  CONSTRAINT "combine_set_card_set_id_card_id_unique" UNIQUE ("set_id", "card_id"),
  CONSTRAINT "combine_set_card_card_id_fkey" FOREIGN KEY ("card_id") REFERENCES "card" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "combine_set_card_set_id_fkey" FOREIGN KEY ("set_id") REFERENCES "combine_set" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "combine_set_card_card_id_idx" to table: "combine_set_card"
CREATE INDEX "combine_set_card_card_id_idx" ON "combine_set_card" ("card_id");
-- Create "user_combine_hint" table
CREATE TABLE "user_combine_hint" (
  "user_id" uuid NOT NULL,
  "set_card_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("user_id", "set_card_id"),
  CONSTRAINT "user_combine_hint_set_card_id_fkey" FOREIGN KEY ("set_card_id") REFERENCES "combine_set_card" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "user_combine_hint_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "account" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "user_combine_hint_set_card_id_idx" to table: "user_combine_hint"
CREATE INDEX "user_combine_hint_set_card_id_idx" ON "user_combine_hint" ("set_card_id");

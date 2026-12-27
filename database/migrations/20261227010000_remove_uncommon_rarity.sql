-- Postgres cannot drop an enum value, so the type is replaced.
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM "public"."card" WHERE "rarity" = 'uncommon')
    OR EXISTS (SELECT 1 FROM "public"."user_pack_pity" WHERE "rarity" = 'uncommon')
    OR EXISTS (SELECT 1 FROM "public"."user_pull_history" WHERE "rarity" = 'uncommon')
  THEN
    RAISE EXCEPTION 'card, user_pack_pity or user_pull_history still has uncommon rows; give them another rarity first';
  END IF;
END $$;
ALTER TYPE "public"."card_rarity" RENAME TO "card_rarity_old";
CREATE TYPE "public"."card_rarity" AS ENUM ('common', 'rare', 'epic', 'legendary', 'prismatic');
ALTER TABLE "public"."card" ALTER COLUMN "rarity" TYPE "public"."card_rarity" USING "rarity"::text::"public"."card_rarity";
ALTER TABLE "public"."user_pack_pity" ALTER COLUMN "rarity" TYPE "public"."card_rarity" USING "rarity"::text::"public"."card_rarity";
ALTER TABLE "public"."user_pull_history" ALTER COLUMN "rarity" TYPE "public"."card_rarity" USING "rarity"::text::"public"."card_rarity";
DROP TYPE "public"."card_rarity_old";

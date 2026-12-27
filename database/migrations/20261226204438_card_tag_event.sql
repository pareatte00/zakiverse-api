-- Create enum type "card_event"
CREATE TYPE "public"."card_event" AS ENUM ('new_year', 'chinese_new_year', 'valentine', 'songkran', 'halloween', 'loy_krathong', 'christmas');
-- Modify "card_tag" table
ALTER TABLE "public"."card_tag" ADD COLUMN "event" "public"."card_event" NULL;

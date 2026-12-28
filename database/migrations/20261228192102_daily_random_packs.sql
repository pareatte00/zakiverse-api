-- Add value to enum type: "rotation_type"
ALTER TYPE "rotation_type" ADD VALUE 'daily' AFTER 'none';
-- Add value to enum type: "rotation_order_mode"
ALTER TYPE "rotation_order_mode" ADD VALUE 'random';
-- Modify "pack_pool" table
ALTER TABLE "pack_pool" DROP COLUMN "preview_days", ADD COLUMN "round_started_at" timestamptz NULL;

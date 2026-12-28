-- The daily coins come back at 8 PM in Thailand with everything else, not 24 hours after the last claim
UPDATE "check_in_plan" SET "reset_policy" = 'daily_reset', "updated_at" = NOW() WHERE "code" = 'DAILY';

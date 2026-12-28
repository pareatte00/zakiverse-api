-- The daily coins every player gets. A normal pack costs 100, so each day pays for two or more
INSERT INTO "check_in_plan" ("code", "name", "description", "type", "interval", "max_claims", "rewards", "reset_policy") VALUES
  ('DAILY', 'Daily coins', 'Come back every day', 'streak', 86400, 7, '[{"day": 1, "type": "coin", "amount": 200},{"day": 2, "type": "coin", "amount": 200},{"day": 3, "type": "coin", "amount": 200},{"day": 4, "type": "coin", "amount": 400},{"day": 5, "type": "coin", "amount": 200},{"day": 6, "type": "coin", "amount": 200},{"day": 7, "type": "coin", "amount": 500}]', 'rolling')
ON CONFLICT ("code") DO UPDATE SET "name" = EXCLUDED."name", "rewards" = EXCLUDED."rewards", "updated_at" = NOW();

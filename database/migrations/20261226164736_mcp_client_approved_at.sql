-- An approved AI client keeps its registration once its connections are gone.
ALTER TABLE "public"."mcp_client" ADD COLUMN "approved_at" timestamptz NULL;
UPDATE "public"."mcp_client" AS c SET "approved_at" = g."approved_at"
FROM (
  SELECT "client_id", MAX("approved_at") AS "approved_at"
  FROM "public"."mcp_grant" WHERE "approved_at" IS NOT NULL GROUP BY "client_id"
) AS g
WHERE g."client_id" = c."id";

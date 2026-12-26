#!/bin/sh
set -e

export DEPLOY_PORT="${DEPLOY_PORT:-${PORT:-8080}}"

# Atlas needs a direct connection — its session-level migration lock and the
# search_path startup parameter do not survive a transaction-mode pooler.
MIGRATE_HOST="${MIGRATE_DATABASE_HOST:-$DATABASE_HOST}"
MIGRATE_PORT="${MIGRATE_DATABASE_PORT:-$DATABASE_PORT}"
MIGRATE_NAME="${MIGRATE_DATABASE_NAME:-$DATABASE_NAME}"

# Construct DATABASE_URL with search_path=public for single-schema databases (DO)
# lock_timeout: a migration blocked by live queries fails the deploy after 3s instead of stalling them.
# txmode-none CREATE INDEX CONCURRENTLY files: SET lock_timeout = 0 and DROP INDEX CONCURRENTLY IF EXISTS first.
DATABASE_URL="postgres://${DATABASE_USERNAME}:${DATABASE_PASSWORD}@${MIGRATE_HOST}:${MIGRATE_PORT}/${MIGRATE_NAME}?sslmode=${DATABASE_SSL_MODE:-require}&search_path=public&lock_timeout=3s"

# Run Atlas migrations. non-linear: a file older than the newest one this
# database already ran is applied instead of failing the deploy, since branches
# land in any order and every file must still run once on every database.
echo "Running database migrations..."
atlas migrate apply \
  --url "$DATABASE_URL" \
  --dir "file:///app/database/migrations/" \
  --exec-order non-linear
echo "Migrations complete."

# Execute the main process
exec "$@"

#!/bin/sh
set -e

# Decode the Firebase service account if provided via env var
if [ -n "$FIREBASE_CREDENTIAL_JSON" ]; then
  mkdir -p /app/config_file
  echo "$FIREBASE_CREDENTIAL_JSON" | base64 -d > /app/config_file/firebase.json
  export FIREBASE_CREDENTIAL_PATH=/app/config_file/firebase.json
fi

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
MIGRATIONS_DIR="${MIGRATIONS_DIR:-/app/database/migrations/}"
migrate() {
  atlas migrate apply --url "$DATABASE_URL" --dir "file://$MIGRATIONS_DIR" --exec-order non-linear "$@"
}

echo "Running database migrations..."
if ! OUTPUT=$(migrate 2>&1); then
  echo "$OUTPUT"
  # Databases created before migrations existed already hold what the baseline
  # file creates, so mark it as run. Any other failure stops the deploy.
  case "$OUTPUT" in *"database is not clean"*) ;; *) exit 1 ;; esac
  if ! atlas schema inspect --url "$DATABASE_URL" | grep -q '^table "account_pull_history"'; then
    echo "The database has tables but is not a Zakiverse one; not migrating it." >&2
    exit 1
  fi
  echo "Existing database without migration history: starting after the baseline."
  migrate --baseline 20260415000000
else
  echo "$OUTPUT"
fi
echo "Migrations complete."

# Execute the main process
exec "$@"

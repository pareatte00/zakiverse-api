#!/usr/bin/env bash
# Puts a backup in place of the database at DATABASE_URL:
#   ./restore.sh                 the newest
#   ./restore.sh 2027-01-05      the newest of that day
set -euo pipefail
. "$(dirname "$0")/lib.sh"

fetch_backups
file=$(find "$work/backups" -name "zakiverse-${1:-}*.dump" | sort | tail -n 1)
[ -n "$file" ] || { echo "No such backup" >&2; exit 1; }

# What is there now stays as a file
$PG pg_dump -Fc --no-owner --no-privileges -d "$DATABASE_URL" > "$work/old.dump"
old="before-restore-$(TZ=Asia/Bangkok date +%F-%H%M%S).dump"
cp "$work/old.dump" "$work/backups/$old"
prune before-restore 5
cp "$file" "$work/chosen.dump"
push_backups "Before restoring $(basename "$file")"

# All of it or nothing
{
  echo "SET client_min_messages = warning;"
  echo "DROP SCHEMA public CASCADE;"
  echo "DROP SCHEMA IF EXISTS atlas_schema_revisions CASCADE;"
  echo "CREATE SCHEMA public;"
  echo "GRANT USAGE ON SCHEMA public TO PUBLIC;"
  echo "COMMENT ON SCHEMA public IS 'standard public schema';"
  $PG pg_restore --no-owner --no-privileges -f - < "$work/chosen.dump"
} > "$work/restore.sql"
$PG psql -q -v ON_ERROR_STOP=1 --single-transaction -d "$DATABASE_URL" < "$work/restore.sql" > /dev/null
echo "Restored $(basename "$file"). The database from before is $old"

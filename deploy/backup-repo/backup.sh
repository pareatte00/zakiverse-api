#!/usr/bin/env bash
# Copies the database at DATABASE_URL to the branch "backups" of this repo.
# PG runs a PostgreSQL tool next to an empty test database.
set -euo pipefail
. "$(dirname "$0")/lib.sh"

KEEP=30
$PG pg_dump -Fc --no-owner --no-privileges -d "$DATABASE_URL" > "$work/new.dump"

# A backup only counts when it can be restored
$PG dropdb -U postgres --if-exists --force backup_test
$PG createdb -U postgres -T template0 backup_test
$PG pg_restore -U postgres --exit-on-error --no-owner --no-privileges -d backup_test < "$work/new.dump"
players=$($PG psql -U postgres -d backup_test -Atqc "SELECT COUNT(*) FROM account" | tr -d '\r')
$PG dropdb -U postgres --force backup_test

fetch_backups
name="zakiverse-$(TZ=Asia/Bangkok date +%F-%H%M).dump"
mv "$work/new.dump" "$work/backups/$name"
prune zakiverse "$KEEP"
push_backups "Backup $name"
echo "Saved $name with $players players"

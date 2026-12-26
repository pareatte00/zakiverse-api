package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"sort"

	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
)

// scriptLockTimeout bounds how long a startup script may wait for a table lock;
// a waiting DDL statement stalls every query on that table queued behind it.
const scriptLockTimeout = "3s"

// ApplyScripts runs all idempotent SQL scripts at app startup.
// Order matters: functions first (triggers may reference them), then triggers
// (need the tables to already exist, which atlas migrate handles separately),
// then seed data (needs both tables and any triggers in place).
func ApplyScripts(db *sql.DB) {
	applyFunctions(db)
	applyTriggers(db)
	applySeeds(db)
}

func applyFunctions(db *sql.DB) {
	apply(db, "database/schema/function")
}

func applyTriggers(db *sql.DB) {
	apply(db, "database/schema/trigger")
}

func applySeeds(db *sql.DB) {
	apply(db, "database/schema/seed")
}

func apply(db *sql.DB, dir string) {
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		logger.Fatal("Failed to glob sql files",
			logger.Field(cst.LoggerKeyError, err),
			logger.Field("dir", dir),
		)
	}
	sort.Strings(files)

	for _, f := range files {
		content, err := os.ReadFile(f)
		if err != nil {
			logger.Fatal("Failed to read sql file",
				logger.Field(cst.LoggerKeyError, err),
				logger.Field("file", f),
			)
		}

		if err := applyFile(db, string(content)); err != nil {
			logger.Fatal("Failed to apply sql file",
				logger.Field(cst.LoggerKeyError, err),
				logger.Field("file", f),
			)
		}

		logger.Info("Applied sql", logger.Field("file", f))
	}
}

// applyFile runs one file in its own transaction so SET LOCAL never leaks the
// lock timeout onto a pooled connection the app reuses afterwards.
func applyFile(db *sql.DB, content string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec("SET LOCAL lock_timeout = '" + scriptLockTimeout + "'"); err != nil {
		return err
	}
	if _, err := tx.Exec(content); err != nil {
		return err
	}
	return tx.Commit()
}

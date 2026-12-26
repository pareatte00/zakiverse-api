// Package mcpoauth stores the OAuth clients and per-admin grants behind the
// admin MCP server.
package mcpoauth

import (
	"database/sql"

	"github.com/go-jet/jet/v2/qrm"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type Repository struct {
	db qrm.DB
}

func New(db qrm.DB) *Repository {
	return &Repository{db: db}
}

func affectedOne(result sql.Result, err error) (bool, error) {
	if err != nil {
		return false, trace.Wrap(err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return false, trace.Wrap(err)
	}
	return n == 1, nil
}

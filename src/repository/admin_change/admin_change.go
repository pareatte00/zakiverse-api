package adminchange

import (
	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
)

type Repository struct {
	db qrm.DB
}

func New(db qrm.DB) *Repository {
	return &Repository{db: db}
}

// Detail is a change with the admin who made it.
type Detail struct {
	modelx.AdminChange

	Account modelx.Account
}

func detailColumns() postgres.ProjectionList {
	return postgres.ProjectionList{AdminChange.AllColumns, Account.AllColumns}
}

func detailTables() postgres.ReadableTable {
	return AdminChange.INNER_JOIN(Account, Account.ID.EQ(AdminChange.AccountID))
}

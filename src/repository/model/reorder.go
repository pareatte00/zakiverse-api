package model

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
)

// Reorder rewrites sortCol to each id's 0-based position in ids with a single
// CASE update. Rows not listed keep their value; the returned count lets the
// caller detect ids that matched no row.
func Reorder(ctx context.Context, db qrm.DB, table postgres.Table, idCol postgres.ColumnString, sortCol postgres.ColumnInteger, ids []uuid.UUID) (int64, error) {
	caseExpr := postgres.CASE(idCol)
	inExprs := make([]postgres.Expression, len(ids))
	for i, id := range ids {
		caseExpr = caseExpr.WHEN(postgres.UUID(id)).THEN(postgres.Int32(int32(i)))
		inExprs[i] = postgres.UUID(id)
	}

	stmt := table.UPDATE(sortCol).SET(caseExpr).WHERE(idCol.IN(inExprs...))
	result, err := stmt.ExecContext(ctx, db)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

package account

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/src/repository/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllOthersParam struct {
	Pagination pagination.Param
	// ExceptID is the player who looks.
	ExceptID uuid.UUID
	Search   *string
}

type FindAllOthersResult struct {
	Data       []modelx.Account
	Pagination pagination.Param
}

// FindAllOthers returns every account but one, A to Z. With a search the
// shortest names come first, as the closest to what was typed.
func (r *Repository) FindAllOthers(ctx context.Context, param FindAllOthersParam) (result FindAllOthersResult, err error) {
	where := filter.And(
		filter.ILike(param.Search, Account.Username),
		Account.ID.NOT_EQ(postgres.UUID(param.ExceptID)),
	)

	var countDest model.Count
	countStmt := countDest.SelectStmt().FROM(Account).WHERE(where)
	if err = countStmt.QueryContext(ctx, r.db, &countDest); err != nil {
		return result, trace.Wrap(err)
	}

	result.Pagination = param.Pagination.SetTotalItems(countDest.Count)
	if param.Pagination.Offset() >= countDest.Count {
		return result, nil
	}

	order := []postgres.OrderByClause{postgres.LOWER(Account.Username).ASC(), Account.ID.ASC()}
	if param.Search != nil {
		order = append([]postgres.OrderByClause{postgres.LENGTH(Account.Username).ASC()}, order...)
	}

	stmt := postgres.SELECT(Account.AllColumns).
		FROM(Account).
		WHERE(where).
		ORDER_BY(order...).
		LIMIT(param.Pagination.PageSize()).
		OFFSET(param.Pagination.Offset())

	if err = stmt.QueryContext(ctx, r.db, &result.Data); err != nil {
		return result, trace.Wrap(err)
	}
	return result, nil
}

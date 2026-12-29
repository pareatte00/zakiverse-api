package cardtag

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/src/repository/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllParam struct {
	Pagination pagination.Param
	Search     *string
	InPool     bool // only those with a card in a pack that is in an opened pool
}

type FindAllResult struct {
	Data       []modelx.CardTag
	Pagination pagination.Param
}

func (r *Repository) FindAll(ctx context.Context, param FindAllParam) (result FindAllResult, err error) {
	where := param.Where()

	var countDest model.Count
	countStmt := countDest.SelectStmt().FROM(CardTag).WHERE(where)
	if err = countStmt.QueryContext(ctx, r.db, &countDest); err != nil {
		return result, trace.Wrap(err)
	}

	result.Pagination = param.Pagination.SetTotalItems(countDest.Count)
	if param.Pagination.Offset() >= countDest.Count {
		return result, nil
	}

	stmt := postgres.SELECT(CardTag.AllColumns).
		FROM(CardTag).
		WHERE(where).
		ORDER_BY(CardTag.Name.ASC(), CardTag.ID.ASC()).
		LIMIT(param.Pagination.PageSize()).
		OFFSET(param.Pagination.Offset())

	if err = stmt.QueryContext(ctx, r.db, &result.Data); err != nil {
		return result, trace.Wrap(err)
	}
	return result, nil
}

func (p FindAllParam) Where() postgres.BoolExpression {
	return filter.And(
		filter.ILike(p.Search, CardTag.Name),
		isInPool(p.InPool),
	)
}

func isInPool(inPool bool) postgres.BoolExpression {
	if !inPool {
		return nil
	}
	return postgres.EXISTS(
		postgres.SELECT(Card.ID).
			FROM(
				Card.
					INNER_JOIN(PackCard, PackCard.CardID.EQ(Card.ID)).
					INNER_JOIN(Pack, Pack.ID.EQ(PackCard.PackID)),
			).
			WHERE(Card.TagID.EQ(CardTag.ID).AND(filter.InOpenedPool())),
	)
}

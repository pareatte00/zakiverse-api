package userpullhistory

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/src/repository/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllParam struct {
	Pagination pagination.Param
	UserID     *uuid.UUID
	PackID     *uuid.UUID
}

type FindAllResult struct {
	Data       []Detail
	Pagination pagination.Param
}

func (r *Repository) FindAll(ctx context.Context, param FindAllParam) (result FindAllResult, err error) {
	where := param.Where()

	var countDest model.Count
	countStmt := countDest.SelectStmt().FROM(UserPullHistory).WHERE(where)
	if err = countStmt.QueryContext(ctx, r.db, &countDest); err != nil {
		return result, trace.Wrap(err)
	}

	result.Pagination = param.Pagination.SetTotalItems(countDest.Count)
	if param.Pagination.Offset() >= countDest.Count {
		return result, nil
	}

	stmt := postgres.SELECT(UserPullHistory.AllColumns, Card.AllColumns, CardTag.AllColumns, Anime.AllColumns.Except(Anime.Synopsis)).
		FROM(
			UserPullHistory.
				INNER_JOIN(Card, Card.ID.EQ(UserPullHistory.CardID)).
				INNER_JOIN(CardTag, CardTag.ID.EQ(Card.TagID)).
				INNER_JOIN(Anime, Anime.ID.EQ(Card.AnimeID)),
		).
		WHERE(where).
		ORDER_BY(UserPullHistory.PulledAt.DESC(), UserPullHistory.ID.DESC()).
		LIMIT(param.Pagination.PageSize()).
		OFFSET(param.Pagination.Offset())

	if err = stmt.QueryContext(ctx, r.db, &result.Data); err != nil {
		return result, trace.Wrap(err)
	}
	return result, nil
}

func (p FindAllParam) Where() postgres.BoolExpression {
	return filter.And(
		filter.EqUUID(UserPullHistory.UserID, p.UserID),
		filter.EqUUID(UserPullHistory.PackID, p.PackID),
	)
}

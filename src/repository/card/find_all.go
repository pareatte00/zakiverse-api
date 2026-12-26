package card

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	"github.com/zakiverse/zakiverse-api/core/sort"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/src/repository/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllParam struct {
	Pagination pagination.Param
	Sort       sort.Param
	Search     *string
	Rarity     *string
	TagID      *uuid.UUID
	AnimeID    *uuid.UUID
}

type FindAllResult struct {
	Data       []Detail
	Pagination pagination.Param
}

func (r *Repository) FindAll(ctx context.Context, param FindAllParam) (result FindAllResult, err error) {
	where := param.Where()

	var countDest model.Count
	countStmt := countDest.SelectStmt().FROM(detailTables()).WHERE(where)
	if err = countStmt.QueryContext(ctx, r.db, &countDest); err != nil {
		return result, trace.Wrap(err)
	}

	result.Pagination = param.Pagination.SetTotalItems(countDest.Count)
	if param.Pagination.Offset() >= countDest.Count {
		return result, nil
	}

	stmt := postgres.SELECT(detailColumns()).
		FROM(detailTables()).
		WHERE(where).
		ORDER_BY(sortSpec.Apply(param.Sort), Card.Name.ASC(), Card.ID.ASC()).
		LIMIT(param.Pagination.PageSize()).
		OFFSET(param.Pagination.Offset())

	if err = stmt.QueryContext(ctx, r.db, &result.Data); err != nil {
		return result, trace.Wrap(err)
	}
	return result, nil
}

func (p FindAllParam) Where() postgres.BoolExpression {
	return filter.And(
		filter.ILike(p.Search, Card.Name, Anime.Title),
		eqRarity(p.Rarity),
		filter.EqUUID(Card.TagID, p.TagID),
		filter.EqUUID(Card.AnimeID, p.AnimeID),
	)
}

func eqRarity(v *string) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return Card.Rarity.EQ(postgres.NewEnumValue(*v))
}

var sortSpec = sort.NewSpec(Card.Name.ASC()).
	Allow("name", Card.Name).
	Allow("rarity", Card.Rarity).
	Allow("favorite", Card.Favorite)

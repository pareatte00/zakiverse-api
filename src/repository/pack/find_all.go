package pack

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
	Search     *string
	Unassigned *bool
	InPool     bool // only those in an opened pool
	PoolID     *uuid.UUID
	Event      *string
	IsEvent    *bool
	IDs        []uuid.UUID // nil keeps every pack, empty keeps none
}

type FindAllResult struct {
	Data       []WithCardCount
	Pagination pagination.Param
}

func (r *Repository) FindAll(ctx context.Context, param FindAllParam) (result FindAllResult, err error) {
	where := param.Where()

	var countDest model.Count
	countStmt := countDest.SelectStmt().FROM(Pack).WHERE(where)
	if err = countStmt.QueryContext(ctx, r.db, &countDest); err != nil {
		return result, trace.Wrap(err)
	}

	result.Pagination = param.Pagination.SetTotalItems(countDest.Count)
	if param.Pagination.Offset() >= countDest.Count {
		return result, nil
	}

	stmt := postgres.SELECT(
		Pack.AllColumns,
		postgres.COUNT(PackCard.ID).AS("with_card_count.total_cards"),
		mainEvent().AS("with_card_count.event"),
		poolName().AS("with_card_count.pool_name"),
	).
		FROM(Pack.LEFT_JOIN(PackCard, PackCard.PackID.EQ(Pack.ID))).
		WHERE(where).
		GROUP_BY(Pack.ID).
		ORDER_BY(Pack.SortOrder.ASC(), Pack.CreatedAt.DESC()).
		LIMIT(param.Pagination.PageSize()).
		OFFSET(param.Pagination.Offset())

	if err = stmt.QueryContext(ctx, r.db, &result.Data); err != nil {
		return result, trace.Wrap(err)
	}
	return result, nil
}

func (p FindAllParam) Where() postgres.BoolExpression {
	return filter.And(
		filter.ILike(p.Search, Pack.Code, Pack.Name),
		filter.IsNull(Pack.PoolID, p.Unassigned),
		isInPool(p.InPool),
		filter.EqUUID(Pack.PoolID, p.PoolID),
		hasEventCard(p.Event),
		isEventPack(p.IsEvent),
		inIDs(p.IDs),
	)
}

func isInPool(inPool bool) postgres.BoolExpression {
	if !inPool {
		return nil
	}
	return filter.InOpenedPool()
}

func inIDs(ids []uuid.UUID) postgres.BoolExpression {
	if ids == nil {
		return nil
	}
	if len(ids) == 0 {
		return postgres.Bool(false)
	}
	return filter.InUUIDs(Pack.ID, ids)
}

func hasEventCard(event *string) postgres.BoolExpression {
	if event == nil {
		return nil
	}
	return existsCardWhere(CardTag.Event.EQ(postgres.NewEnumValue(*event)))
}

// isEventPack tells the packs with an event card from the ones without any.
func isEventPack(v *bool) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	has := existsCardWhere(CardTag.Event.IS_NOT_NULL())
	if *v {
		return has
	}
	return postgres.NOT(has)
}

func existsCardWhere(condition postgres.BoolExpression) postgres.BoolExpression {
	// PackCard is already joined by the query around this one.
	entry := PackCard.AS("event_card")
	return postgres.EXISTS(
		postgres.SELECT(entry.ID).
			FROM(
				entry.
					INNER_JOIN(Card, Card.ID.EQ(entry.CardID)).
					INNER_JOIN(CardTag, CardTag.ID.EQ(Card.TagID)),
			).
			WHERE(entry.PackID.EQ(Pack.ID).AND(condition)),
	)
}

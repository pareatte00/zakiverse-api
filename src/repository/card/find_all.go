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
	PoolID     *uuid.UUID // the cards in the packs of this pool
	Event      *string
	IsEvent    *bool // true for the cards of any event, false for the rest

	// UserID is whose cards Owned and the obtained_at and level sorts look at.
	UserID uuid.UUID
	Owned  *bool

	// InPool keeps what UserID may see: the cards of packs in an opened pool and the ones they own.
	InPool bool
}

type FindAllResult struct {
	Data       []Detail
	Pagination pagination.Param
}

func (r *Repository) FindAll(ctx context.Context, param FindAllParam) (result FindAllResult, err error) {
	where := param.Where()

	// At most one row per card, so the join never repeats a card.
	tables := detailTables().LEFT_JOIN(UserCard,
		UserCard.CardID.EQ(Card.ID).AND(UserCard.UserID.EQ(postgres.UUID(param.UserID))),
	)

	var countDest model.Count
	countStmt := countDest.SelectStmt().FROM(tables).WHERE(where)
	if err = countStmt.QueryContext(ctx, r.db, &countDest); err != nil {
		return result, trace.Wrap(err)
	}

	result.Pagination = param.Pagination.SetTotalItems(countDest.Count)
	if param.Pagination.Offset() >= countDest.Count {
		return result, nil
	}

	stmt := postgres.SELECT(detailColumns()).
		FROM(tables).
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
		isOfPool(p.PoolID),
		eqEvent(p.Event),
		isEventCard(p.IsEvent),
		isOwned(p.Owned),
		isInPool(p.InPool),
	)
}

func eqRarity(v *string) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return Card.Rarity.EQ(postgres.NewEnumValue(*v))
}

// isOfPool leaves out a pool that has not opened, also for the cards the user
// owns already, so nobody learns what is in it.
func isOfPool(poolID *uuid.UUID) postgres.BoolExpression {
	if poolID == nil {
		return nil
	}
	return postgres.EXISTS(
		postgres.SELECT(PackCard.ID).
			FROM(PackCard.INNER_JOIN(Pack, Pack.ID.EQ(PackCard.PackID))).
			WHERE(postgres.AND(
				PackCard.CardID.EQ(Card.ID),
				Pack.PoolID.EQ(postgres.UUID(*poolID)),
				filter.InOpenedPool(),
			)),
	)
}

func eqEvent(v *string) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return CardTag.Event.EQ(postgres.NewEnumValue(*v))
}

func isEventCard(v *bool) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	if *v {
		return CardTag.Event.IS_NOT_NULL()
	}
	return CardTag.Event.IS_NULL()
}

func isOwned(owned *bool) postgres.BoolExpression {
	if owned == nil {
		return nil
	}
	if *owned {
		return UserCard.ID.IS_NOT_NULL()
	}
	return UserCard.ID.IS_NULL()
}

func isInPool(inPool bool) postgres.BoolExpression {
	if !inPool {
		return nil
	}
	return UserCard.ID.IS_NOT_NULL().OR(postgres.EXISTS(
		postgres.SELECT(PackCard.ID).
			FROM(PackCard.INNER_JOIN(Pack, Pack.ID.EQ(PackCard.PackID))).
			WHERE(PackCard.CardID.EQ(Card.ID).AND(filter.InOpenedPool())),
	))
}

var sortSpec = sort.NewSpec(Card.Name.ASC()).
	Allow("name", Card.Name).
	Allow("rarity", Card.Rarity).
	Allow("favorite", Card.Favorite).
	Allow("obtained_at", UserCard.ObtainedAt).
	Allow("level", UserCard.Level)

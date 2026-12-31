package pack

import (
	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
)

type WithCardCount struct {
	modelx.Pack

	TotalCards int64
	// Event is the one most of the pack's event cards share, nil for a pack
	// without any.
	Event *string
	// PoolName is only there for packs from FindAll.
	PoolName *string
}

func (p WithCardCount) IsEvent() bool {
	return p.Event != nil
}

func poolName() postgres.StringExpression {
	return postgres.StringExp(postgres.SELECT(PackPool.Name).FROM(PackPool).WHERE(PackPool.ID.EQ(Pack.PoolID)))
}

func mainEvent() postgres.StringExpression {
	entry := PackCard.AS("event_card")
	return postgres.StringExp(
		postgres.SELECT(postgres.CAST(CardTag.Event).AS_TEXT()).
			FROM(
				entry.
					INNER_JOIN(Card, Card.ID.EQ(entry.CardID)).
					INNER_JOIN(CardTag, CardTag.ID.EQ(Card.TagID)),
			).
			WHERE(entry.PackID.EQ(Pack.ID).AND(CardTag.Event.IS_NOT_NULL())).
			GROUP_BY(CardTag.Event).
			ORDER_BY(postgres.COUNT(entry.ID).DESC(), CardTag.Event.ASC()).
			LIMIT(1),
	)
}

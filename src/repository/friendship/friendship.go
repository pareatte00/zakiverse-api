package friendship

import (
	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
)

type Repository struct {
	db qrm.DB
}

func New(db qrm.DB) *Repository {
	return &Repository{db: db}
}

// between matches the row of two players, whoever of them asked.
func between(a, b uuid.UUID) postgres.BoolExpression {
	return Friendship.RequesterID.EQ(postgres.UUID(a)).AND(Friendship.AddresseeID.EQ(postgres.UUID(b))).
		OR(Friendship.RequesterID.EQ(postgres.UUID(b)).AND(Friendship.AddresseeID.EQ(postgres.UUID(a))))
}

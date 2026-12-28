package inboxmessage

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllParam struct {
	Pagination pagination.Param
}

// Detail is a message with the player it went to, and how many took notice.
type Detail struct {
	modelx.InboxMessage

	Account modelx.Account
	Reads   int64
	Claims  int64
}

type FindAllResult struct {
	Data       []Detail
	Pagination pagination.Param
}

// FindAll lists every message that was sent, newest first.
func (r *Repository) FindAll(ctx context.Context, param FindAllParam) (result FindAllResult, err error) {
	var countDest model.Count
	countStmt := countDest.SelectStmt().FROM(InboxMessage)
	if err = countStmt.QueryContext(ctx, r.db, &countDest); err != nil {
		return result, trace.Wrap(err)
	}

	result.Pagination = param.Pagination.SetTotalItems(countDest.Count)
	if param.Pagination.Offset() >= countDest.Count {
		return result, nil
	}

	stmt := postgres.SELECT(
		InboxMessage.AllColumns,
		Account.AllColumns,
		countReceived(nil).AS("detail.reads"),
		countReceived(UserInboxMessage.ClaimedAt.IS_NOT_NULL()).AS("detail.claims"),
	).
		FROM(InboxMessage.LEFT_JOIN(Account, Account.ID.EQ(InboxMessage.UserID))).
		ORDER_BY(InboxMessage.ID.DESC()).
		LIMIT(param.Pagination.PageSize()).
		OFFSET(param.Pagination.Offset())

	if err = stmt.QueryContext(ctx, r.db, &result.Data); err != nil {
		return result, trace.Wrap(err)
	}
	return result, nil
}

func countReceived(condition postgres.BoolExpression) postgres.IntegerExpression {
	where := UserInboxMessage.MessageID.EQ(InboxMessage.ID)
	if condition != nil {
		where = where.AND(condition)
	}
	return postgres.IntExp(
		postgres.SELECT(postgres.COUNT(UserInboxMessage.UserID)).
			FROM(UserInboxMessage).
			WHERE(where),
	)
}

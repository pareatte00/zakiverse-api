package inboxmessage

import (
	"context"
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	// UserID is who gets it, nil for everybody.
	UserID     *uuid.UUID
	Title      string
	Body       string
	Coin       int32
	EchoTicket int32
	// PackIDs is a JSON list of the packs that opened.
	PackIDs   string
	ExpiresAt *time.Time
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) (row modelx.InboxMessage, err error) {
	stmt := InboxMessage.INSERT(
		InboxMessage.UserID,
		InboxMessage.Title,
		InboxMessage.Body,
		InboxMessage.Coin,
		InboxMessage.EchoTicket,
		InboxMessage.PackIds,
		InboxMessage.ExpiresAt,
	).MODEL(model.InboxMessage{
		UserID:     param.UserID,
		Title:      param.Title,
		Body:       param.Body,
		Coin:       param.Coin,
		EchoTicket: param.EchoTicket,
		PackIds:    param.PackIDs,
		ExpiresAt:  param.ExpiresAt,
	}).RETURNING(InboxMessage.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}

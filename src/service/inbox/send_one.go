package inbox

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	inboxmessagerepo "github.com/zakiverse/zakiverse-api/src/repository/inbox_message"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type SendOneParam struct {
	// Username is who gets it, nil for everybody.
	Username   *string
	Title      string
	Body       string
	Coin       int32
	EchoTicket int32
	ExpiresAt  *time.Time
}

// SendOne puts news or a gift in the inbox of one player or of everybody.
func (s *Service) SendOne(ctx context.Context, param SendOneParam) (modelx.InboxMessage, code.I) {
	var userID *uuid.UUID
	if param.Username != nil {
		account, found, err := s.repository.Account.FindOneByUsername(ctx, *param.Username)
		if err != nil {
			return modelx.InboxMessage{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !found {
			return modelx.InboxMessage{}, code.InboxUnknownPlayer.Err()
		}
		userID = &account.ID
	}

	message, err := s.repository.InboxMessage.CreateOne(ctx, inboxmessagerepo.CreateOneParam{
		UserID:     userID,
		Title:      param.Title,
		Body:       param.Body,
		Coin:       param.Coin,
		EchoTicket: param.EchoTicket,
		PackIDs:    "[]",
		ExpiresAt:  param.ExpiresAt,
	})
	if err != nil {
		return modelx.InboxMessage{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return message, code.OK()
}

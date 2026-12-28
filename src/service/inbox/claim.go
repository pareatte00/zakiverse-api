package inbox

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/repository"
	inboxmessagerepo "github.com/zakiverse/zakiverse-api/src/repository/inbox_message"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type ClaimPayload struct {
	Coin    int32
	Tickets int32
}

// Claim pays the gifts among the messages. A gift is marked and paid together,
// so a double tap cannot be paid twice.
func (s *Service) Claim(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) (ClaimPayload, code.I) {
	now := time.Now()

	received, err := s.findReceived(ctx, userID, now)
	if err != nil {
		return ClaimPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	gifts := make(map[uuid.UUID]inboxmessagerepo.Received)
	var giftIDs []uuid.UUID
	for _, message := range received {
		if message.ClaimedAt == nil && message.Coin+message.EchoTicket > 0 && slices.Contains(ids, message.ID) {
			gifts[message.ID] = message
			giftIDs = append(giftIDs, message.ID)
		}
	}
	if len(giftIDs) == 0 {
		return ClaimPayload{}, code.InboxNothingToClaim.Err()
	}

	var payload ClaimPayload
	codeErr := s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		if err := txRepo.UserInboxMessage.ReadMany(ctx, userID, giftIDs); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		claimed, err := txRepo.UserInboxMessage.ClaimMany(ctx, userID, giftIDs)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if len(claimed) == 0 {
			return code.InboxNothingToClaim.Err()
		}

		var coin, tickets int32
		for _, row := range claimed {
			coin += gifts[row.MessageID].Coin
			tickets += gifts[row.MessageID].EchoTicket
		}
		payload.Coin, payload.Tickets, err = txRepo.PayReward(ctx, userID, coin, tickets, now)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	})
	if !codeErr.OK() {
		return ClaimPayload{}, codeErr
	}
	return payload, code.OK()
}

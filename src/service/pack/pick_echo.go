package pack

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	userechopickrepo "github.com/zakiverse/zakiverse-api/src/repository/user_echo_pick"
	"github.com/zakiverse/zakiverse-api/util/gameday"
	"github.com/zakiverse/zakiverse-api/util/random"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type EchoPickPayload struct {
	Card    PulledCard
	Coin    int32
	Tickets int32
}

// PickEcho gives the player a copy of one card of the echo, each as likely as
// the others, for one Echo ticket. spot
// is which of the cards they tapped, which changes nothing but their challenges. The player who opened the pack keeps theirs.
func (s *Service) PickEcho(ctx context.Context, userID, echoID uuid.UUID, spot *int32) (EchoPickPayload, code.I) {
	now := time.Now()

	echo, found, err := s.repository.Echo.FindOneById(ctx, echoID)
	if err != nil {
		return EchoPickPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return EchoPickPayload{}, code.ModelNotFound.Err()
	}
	if echo.UserID != nil && *echo.UserID == userID {
		return EchoPickPayload{}, code.EchoOwnPack.Err()
	}
	if !now.Before(echo.ExpiresAt) {
		return EchoPickPayload{}, code.EchoExpired.Err()
	}

	byEcho, err := s.repository.Echo.FindCards(ctx, []uuid.UUID{echoID})
	if err != nil {
		return EchoPickPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	cards := byEcho[echoID]
	if len(cards) == 0 {
		return EchoPickPayload{}, code.ModelNotFound.Err()
	}
	card := cards[random.IntN(len(cards))]

	payload := EchoPickPayload{Card: PulledCard{Card: CardDetail{
		PackCard: modelx.PackCard{PackID: echo.PackID, CardID: card.CardID},
		Card:     card.Card,
		Anime:    card.Anime,
		CardTag:  card.CardTag,
	}}}
	codeErr := s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		if err := txRepo.UserBalance.Ensure(ctx, userID); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		// Adding nothing still locks the balance, as a pull does, so the two
		// cannot both hand out the same new card.
		balance, _, err := txRepo.UserBalance.AddCoin(ctx, userID, 0)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}

		today := gameday.Date(now)
		tickets, since := balance.EchoTicketsAt(now)
		if tickets < 1 {
			return code.EchoNoTicket.Err()
		}
		payload.Tickets = tickets - 1
		if err := txRepo.UserBalance.SetEchoTicket(ctx, userID, payload.Tickets, since); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}

		_, isOwned, err := txRepo.UserCard.FindOneByUserAndCard(ctx, userID, card.CardID)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		err = txRepo.UserEchoPick.CreateOne(ctx, userechopickrepo.CreateOneParam{
			UserID:   userID,
			EchoID:   echoID,
			CardID:   card.CardID,
			PickedOn: today,
			Spot:     spot,
			IsNew:    !isOwned,
		})
		if pgerror.IsUniqueViolation(err) {
			return code.EchoAlreadyPicked.Err()
		}
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}

		if codeErr := s.grant(ctx, txRepo, userID, &payload.Card); !codeErr.OK() {
			return codeErr
		}
		if payload.Card.CoinsGained > 0 {
			balance, _, err = txRepo.UserBalance.AddCoin(ctx, userID, payload.Card.CoinsGained)
			if err != nil {
				return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
			}
		}
		payload.Coin = balance.Coin
		return code.OK()
	})
	if !codeErr.OK() {
		return EchoPickPayload{}, codeErr
	}
	return payload, code.OK()
}

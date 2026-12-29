package pack

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	echorepo "github.com/zakiverse/zakiverse-api/src/repository/echo"
	"github.com/zakiverse/zakiverse-api/util/gameday"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const (
	maxEchoes = 40
	// Somebody who opens many packs must not push everyone else off the list.
	maxEchoesPerPlayer = 10
	// How many of the newest are looked through to fill the list.
	echoSearchSize = 500
)

type EchoDetail struct {
	echorepo.Detail

	Cards []echorepo.CardDetail
	// IsPicked is true when the player already took a card from it.
	IsPicked bool
}

type EchoList struct {
	Echoes  []EchoDetail
	Tickets int32
	// NextTicketAt is when the next free one comes, nil while there are too many
	// left for it to add up.
	NextTicketAt *time.Time
}

func (s *Service) FindEchoes(ctx context.Context, userID uuid.UUID) (EchoList, code.I) {
	now := time.Now()

	if err := s.ensureDailyEchoes(ctx, now); err != nil {
		return EchoList{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	open, err := s.repository.Echo.FindAllOpen(ctx, userID, now, echoSearchSize)
	if err != nil {
		return EchoList{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	// An open echo is at most a day old, so older picks cannot be of one.
	echoes, err := s.echoDetails(ctx, userID, selectEchoes(open), now.Add(-echoLifetime))
	if err != nil {
		return EchoList{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	balance, _, err := s.repository.UserBalance.FindOneByUserId(ctx, userID)
	if err != nil {
		return EchoList{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	tickets, since := balance.EchoTicketsAt(now)
	list := EchoList{Echoes: echoes, Tickets: tickets}
	if tickets < modelx.MaxFreeEchoTickets {
		next := since.Add(modelx.EchoTicketEvery)
		list.NextTicketAt = &next
	}
	return list, code.OK()
}

// echoDetails adds the cards, and whether the player picked one since then.
func (s *Service) echoDetails(ctx context.Context, userID uuid.UUID, echoes []echorepo.Detail, since time.Time) ([]EchoDetail, error) {
	ids := make([]uuid.UUID, len(echoes))
	for i, echo := range echoes {
		ids[i] = echo.ID
	}
	cards, err := s.repository.Echo.FindCards(ctx, ids)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	picks, err := s.repository.UserEchoPick.FindAllSince(ctx, userID, gameday.Date(since))
	if err != nil {
		return nil, trace.Wrap(err)
	}

	picked := make(map[uuid.UUID]bool, len(picks))
	for _, pick := range picks {
		picked[pick.EchoID] = true
	}
	out := make([]EchoDetail, len(echoes))
	for i, echo := range echoes {
		out[i] = EchoDetail{Detail: echo, Cards: cards[echo.ID], IsPicked: picked[echo.ID]}
	}
	return out, nil
}

// selectEchoes shortens the list, which is newest first: the daily ones go on
// top, big pulls always find a place, and other packs share what is left.
func selectEchoes(open []echorepo.Detail) []echorepo.Detail {
	keep := make([]bool, len(open))
	kept := 0
	for i, echo := range open {
		if kept < maxEchoes && (echo.DailyOn != nil || echo.IsBigPull) {
			keep[i] = true
			kept++
		}
	}
	perPlayer := make(map[uuid.UUID]int)
	for i, echo := range open {
		if keep[i] || echo.UserID == nil || kept >= maxEchoes || perPlayer[*echo.UserID] >= maxEchoesPerPlayer {
			continue
		}
		keep[i] = true
		kept++
		perPlayer[*echo.UserID]++
	}

	out := make([]echorepo.Detail, 0, kept)
	for i, echo := range open {
		switch {
		case !keep[i]:
		case echo.DailyOn != nil:
			out = slices.Insert(out, 0, echo)
		default:
			out = append(out, echo)
		}
	}
	return out
}

package pack

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packcardrepo "github.com/zakiverse/zakiverse-api/src/repository/pack_card"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CardDetail = packcardrepo.Detail

type FindOneByIdPayload struct {
	Pack  modelx.Pack
	Cards []CardDetail
}

// Event is the one most of the pack's event cards share, nil without any.
func (p FindOneByIdPayload) Event() *string {
	counts := map[string]int{}
	for _, card := range p.Cards {
		if card.CardTag.Event != nil {
			counts[card.CardTag.Event.String()]++
		}
	}

	var main *string
	for event, count := range counts {
		if main == nil || count > counts[*main] || count == counts[*main] && event < *main {
			main = &event
		}
	}
	return main
}

func hasEventCard(cards []CardDetail) bool {
	return slices.ContainsFunc(cards, func(card CardDetail) bool { return card.CardTag.Event != nil })
}

func (s *Service) FindOneById(ctx context.Context, id uuid.UUID) (FindOneByIdPayload, code.I) {
	pack, found, err := s.repository.Pack.FindOneById(ctx, id)
	if err != nil {
		return FindOneByIdPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return FindOneByIdPayload{}, code.ModelNotFound.Err()
	}

	cards, err := s.repository.PackCard.FindAllByPack(ctx, id)
	if err != nil {
		return FindOneByIdPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return FindOneByIdPayload{Pack: pack, Cards: cards}, code.OK()
}

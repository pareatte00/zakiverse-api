package card

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	packcardrepo "github.com/zakiverse/zakiverse-api/src/repository/pack_card"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type PackRef = packcardrepo.PackRef

// FindPacks maps each of cardIDs to the packs it can be pulled from.
func (s *Service) FindPacks(ctx context.Context, cardIDs []uuid.UUID) (map[uuid.UUID][]PackRef, code.I) {
	packs, err := s.repository.PackCard.FindPacksByCards(ctx, cardIDs)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return packs, code.OK()
}

package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type Pity struct {
	Rarity    string
	Counter   int32
	Threshold int32
}

// FindPity returns how close the user is to each guaranteed rarity of a pack,
// commonest first.
func (s *Service) FindPity(ctx context.Context, userID, packID uuid.UUID) ([]Pity, code.I) {
	pack, found, err := s.repository.Pack.FindOneById(ctx, packID)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return nil, code.ModelNotFound.Err()
	}

	counters, err := s.repository.UserPackPity.FindCounters(ctx, userID, packID)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	thresholds := pack.PackConfig().Pity
	out := make([]Pity, 0, len(thresholds))
	for _, rarity := range rarities {
		if threshold := thresholds[rarity]; threshold > 0 {
			out = append(out, Pity{Rarity: rarity, Counter: counters[rarity], Threshold: threshold})
		}
	}
	return out, code.OK()
}

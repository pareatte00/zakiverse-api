package catalog

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/outbound/tenrai"
)

func (s *Service) FindOneCharacter(ctx context.Context, malID int32) (tenrai.CharacterDetail, code.I) {
	character, found, err := s.outbound.Tenrai.GetCharacter(ctx, malID)
	if err != nil {
		return character, code.CatalogUnavailable.Err().WithError(err)
	}
	if !found {
		return character, notFound("mal_id", malID)
	}
	return character, code.OK()
}

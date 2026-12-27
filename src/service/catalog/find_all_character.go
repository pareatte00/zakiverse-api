package catalog

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/outbound/tenrai"
)

func (s *Service) FindAllCharacter(ctx context.Context, search string, limit int) ([]tenrai.Character, code.I) {
	found, err := s.outbound.Tenrai.SearchCharacters(ctx, search, limit)
	if err != nil {
		return nil, code.CatalogUnavailable.Err().WithError(err)
	}
	return found, code.OK()
}

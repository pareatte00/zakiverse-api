package catalog

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/outbound/tenrai"
)

func (s *Service) FindAllAnime(ctx context.Context, search string, limit int) ([]tenrai.Anime, code.I) {
	found, err := s.outbound.Tenrai.SearchAnime(ctx, search, limit)
	if err != nil {
		return nil, code.CatalogUnavailable.Err().WithError(err)
	}
	return found, code.OK()
}

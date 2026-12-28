package userprofile

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/service/challenge"
)

// FindChallenges returns every challenge and how far any player is.
func (s *Service) FindChallenges(ctx context.Context, identifier string) ([]challenge.Status, code.I) {
	account, codeErr := s.FindAccount(ctx, identifier)
	if !codeErr.OK() {
		return nil, codeErr
	}
	return s.challenge.FindAll(ctx, account.ID)
}

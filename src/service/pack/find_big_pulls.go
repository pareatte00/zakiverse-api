package pack

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const (
	// Longer than an echo stays open, so players also see what they missed.
	bigPullLifetime = 72 * time.Hour
	maxBigPulls     = 30
)

// FindBigPulls lists the Zenith and Eternal cards the other players got.
func (s *Service) FindBigPulls(ctx context.Context, userID uuid.UUID) ([]EchoDetail, code.I) {
	since := time.Now().Add(-bigPullLifetime)

	echoes, err := s.repository.Echo.FindAllBigPulls(ctx, userID, since, maxBigPulls)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	details, err := s.echoDetails(ctx, userID, echoes, since)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return details, code.OK()
}

package push

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (s *Service) Unsubscribe(ctx context.Context, endpoint string) code.I {
	if err := s.repository.PushSubscription.DeleteOne(ctx, endpoint); err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return code.OK()
}

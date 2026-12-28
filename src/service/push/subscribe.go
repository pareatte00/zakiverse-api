package push

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	webpush "github.com/zakiverse/zakiverse-api/src/outbound/web_push"
	pushsubscriptionrepo "github.com/zakiverse/zakiverse-api/src/repository/push_subscription"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type SubscribeParam = pushsubscriptionrepo.UpsertOneParam

func (s *Service) Subscribe(ctx context.Context, param SubscribeParam) code.I {
	if !webpush.IsEndpoint(param.Endpoint) {
		return code.PushUnknownService.Err()
	}
	if err := s.repository.PushSubscription.UpsertOne(ctx, param); err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return code.OK()
}

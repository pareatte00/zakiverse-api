package inbox

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	inboxmessagerepo "github.com/zakiverse/zakiverse-api/src/repository/inbox_message"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type (
	FindAllSentParam   = inboxmessagerepo.FindAllParam
	FindAllSentPayload = inboxmessagerepo.FindAllResult
)

func (s *Service) FindAllSent(ctx context.Context, param FindAllSentParam) (FindAllSentPayload, code.I) {
	result, err := s.repository.InboxMessage.FindAll(ctx, param)
	if err != nil {
		return FindAllSentPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return result, code.OK()
}

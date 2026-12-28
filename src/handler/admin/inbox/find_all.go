package inbox

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	inboxservice "github.com/zakiverse/zakiverse-api/src/service/inbox"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Query
type findAllQuery struct {
	model.PaginationQuery
}

// @Pagination
// @Response 200
type findAllResponse []model.AdminInboxMessageResponse

// @Summary List sent messages
// @Tag Admin / Inbox
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.Inbox.FindAllSent(c.Request.Context(), inboxservice.FindAllSentParam{Pagination: query.Pagination()})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findAllResponse(model.AdminInboxMessageResponse{}.ListModel(payload.Data))).
		WithMeta(payload.Pagination.Response()))
}

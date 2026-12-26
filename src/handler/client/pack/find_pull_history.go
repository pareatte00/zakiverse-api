package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Uri
type findPullHistoryUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Query
type findPullHistoryQuery struct {
	model.PaginationQuery
}

// @Pagination
// @Response 200
type findPullHistoryResponse []model.UserPullHistoryResponse

// @Summary List my pulls in a pack
func (h Handler) FindPullHistory(c *gin.Context) {
	var uri findPullHistoryUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var query findPullHistoryQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.Pack.FindPullHistory(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uuid.MustParse(uri.ID), query.Pagination())
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findPullHistoryResponse(model.UserPullHistoryResponse{}.ListModel(payload.Data))).
		WithMeta(payload.Pagination.Response()))
}

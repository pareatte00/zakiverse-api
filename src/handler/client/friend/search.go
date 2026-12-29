package friend

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Query
type searchQuery struct {
	model.PaginationQuery

	Search *string `form:"search" validate:"omitempty,max=50"`
}

// @Pagination
// @Response 200
type searchResponse []model.FriendResponse

// @Summary List players
// @Description Every other player, or only those with the text in their name.
func (h Handler) Search(c *gin.Context) {
	var query searchQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.Friend.Search(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, query.Search, query.Pagination())
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(searchResponse(model.FriendResponse{}.ListService(payload.Data))).
		WithMeta(payload.Pagination.Response()))
}

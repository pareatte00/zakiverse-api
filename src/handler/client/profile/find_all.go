package profile

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	userprofileservice "github.com/zakiverse/zakiverse-api/src/service/user_profile"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Query
type findAllQuery struct {
	model.PaginationQuery

	Search *string `form:"search" validate:"omitempty,max=100"`
}

// @Pagination
// @Response 200
type findAllResponse []model.UserProfileSummaryResponse

// @Summary Search profiles
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.UserProfile.FindAll(c.Request.Context(), userprofileservice.FindAllParam{
		Pagination: query.Pagination(),
		Search:     query.Search,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findAllResponse(model.UserProfileSummaryResponse{}.ListService(payload.Data))).
		WithMeta(payload.Pagination.Response()))
}

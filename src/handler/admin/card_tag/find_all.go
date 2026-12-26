package cardtag

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	cardtagservice "github.com/zakiverse/zakiverse-api/src/service/card_tag"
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
type findAllResponse []model.CardTagResponse

// @Summary List card tags
// @Tag Admin / Card tag
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.CardTag.FindAll(c.Request.Context(), cardtagservice.FindAllParam{
		Pagination: query.Pagination(),
		Search:     query.Search,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findAllResponse(model.CardTagResponse{}.ListModel(payload.Data))).
		WithMeta(payload.Pagination.Response()))
}

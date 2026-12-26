package anime

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	animeservice "github.com/zakiverse/zakiverse-api/src/service/anime"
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
type findAllResponse []model.AnimeResponse

// @Summary List anime
// @Tag Admin / Anime
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.Anime.FindAll(c.Request.Context(), animeservice.FindAllParam{
		Pagination: query.Pagination(),
		Search:     query.Search,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findAllResponse(model.AnimeResponse{}.ListModel(payload.Data))).
		WithMeta(payload.Pagination.Response()))
}

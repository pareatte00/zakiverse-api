package catalog

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.CatalogUnavailable,
}

// @Query
type findAllAnimeQuery struct {
	Search string `form:"search" validate:"required,max=100"`
	Limit  int    `form:"limit" validate:"omitempty,min=1,max=25"` // default 10
}

// @Response 200
type findAllAnimeResponse []model.CatalogAnimeResponse

// @Summary Search MyAnimeList for an anime
// @Description Finds anime that may not be in Zakiverse yet. Each season is its own entry; members is how many people list it.
// @Tag Admin / Catalog
func (h Handler) FindAllAnime(c *gin.Context) {
	var query findAllAnimeQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	found, codeErr := h.service.Catalog.FindAllAnime(c.Request.Context(), query.Search, limitOr(query.Limit))
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findAllAnimeResponse(model.CatalogAnimeResponse{}.ListModel(found))))
}

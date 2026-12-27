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
type findAllCharacterQuery struct {
	Search string `form:"search" validate:"required,max=100"`
	Limit  int    `form:"limit" validate:"omitempty,min=1,max=25"` // default 10
}

// @Response 200
type findAllCharacterResponse []model.CatalogCharacterResponse

// @Summary Search MyAnimeList for a character
// @Description Most favorited first, with a picture link that works as a card image. image is empty when there is no picture.
// @Tag Admin / Catalog
func (h Handler) FindAllCharacter(c *gin.Context) {
	var query findAllCharacterQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	found, codeErr := h.service.Catalog.FindAllCharacter(c.Request.Context(), query.Search, limitOr(query.Limit))
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findAllCharacterResponse(model.CatalogCharacterResponse{}.ListModel(found))))
}

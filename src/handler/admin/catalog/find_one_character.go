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
	code.ModelNotFound,
}

// @Uri
type findOneCharacterUri struct {
	MalID int32 `uri:"mal_id" validate:"required,min=1"`
}

// @Response 200
type findOneCharacterResponse struct {
	model.CatalogCharacterDetailResponse
}

// @Summary Get a MyAnimeList character
// @Description The character's other pictures, which all work as a card image, and the anime they appear in, whose mal_id, title and image a new card needs as anime_mal_id, anime_title and anime_cover_image.
// @Tag Admin / Catalog
func (h Handler) FindOneCharacter(c *gin.Context) {
	var uri findOneCharacterUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	character, codeErr := h.service.Catalog.FindOneCharacter(c.Request.Context(), uri.MalID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findOneCharacterResponse{model.CatalogCharacterDetailResponse{}.FromModel(character)}))
}

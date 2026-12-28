package profile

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
	code.ModelNotFound,
}

// @Uri
type findCollectionUri struct {
	// An account id or a name.
	Identifier string `uri:"identifier" validate:"required"`
}

// @Response 200
type findCollectionResponse struct {
	model.CollectionResponse
}

// @Summary Get what a player has collected
// @Description Every card and pack there is to get, with the ones the player has.
func (h Handler) FindCollection(c *gin.Context) {
	var uri findCollectionUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	collection, codeErr := h.service.UserProfile.FindCollection(c.Request.Context(), uri.Identifier)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findCollectionResponse{model.CollectionResponse{}.FromService(collection, h.config.Game)}))
}

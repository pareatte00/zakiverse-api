package cardtag

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
type findOneByIdUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Response 200
type findOneByIdResponse struct {
	model.CardTagResponse
}

// @Summary Get a card tag
// @Tag Admin / Card tag
func (h Handler) FindOneById(c *gin.Context) {
	var uri findOneByIdUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	result, codeErr := h.service.CardTag.FindOneById(c.Request.Context(), uuid.MustParse(uri.ID))
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findOneByIdResponse{}.FromModel(result)))
}

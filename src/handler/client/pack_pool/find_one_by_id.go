package packpool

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
	model.PackPoolDetailResponse
}

// @Summary Get a pack pool
// @Description Lists every pack in the pool, in rotation or not.
func (h Handler) FindOneById(c *gin.Context) {
	var uri findOneByIdUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	result, codeErr := h.service.PackPool.FindOneWithPacks(c.Request.Context(), uuid.MustParse(uri.ID))
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findOneByIdResponse{}.FromService(result, h.config.Game)))
}

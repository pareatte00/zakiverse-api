package packpool

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	jetmodel "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.HttpBadRequest,
}

// @Request
type reorderRequest struct {
	BannerType string      `json:"banner_type" validate:"required,oneof=standard featured"`
	IDs        []uuid.UUID `json:"ids" validate:"required,min=1,max=500,unique,dive,gouuid"`
}

// @Response 200
// @Summary Reorder pack pools
// @Description Sets each pool's sort_order to its position in ids, which must list every pool of the banner type.
// @Tag Admin / Pack pool
func (h Handler) Reorder(c *gin.Context) {
	var request reorderRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	if codeErr := h.service.PackPool.Reorder(c.Request.Context(), jetmodel.BannerType(request.BannerType), request.IDs); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, nil)
}

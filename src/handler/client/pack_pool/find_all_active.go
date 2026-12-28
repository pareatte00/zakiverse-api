package packpool

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type findAllActiveResponse []model.PackPoolDetailResponse

// @Summary List active pack pools
// @Description Each pool comes with the packs it offers now.
func (h Handler) FindAllActive(c *gin.Context) {
	pools, codeErr := h.service.PackPool.FindAllActive(c.Request.Context())
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findAllActiveResponse(model.PackPoolDetailResponse{}.ListService(pools, h.config.Game))))
}

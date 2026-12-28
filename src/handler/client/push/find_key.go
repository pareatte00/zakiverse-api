package push

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type findKeyResponse struct {
	// Empty while notifications are off.
	PublicKey string `json:"public_key"`
}

// @Summary Get the key to subscribe to notifications with
func (h Handler) FindKey(c *gin.Context) {
	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findKeyResponse{PublicKey: h.service.Push.PublicKey()}))
}

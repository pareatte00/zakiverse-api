package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
}

// @Uri
type findPityUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

type findPityResponseItem struct {
	Rarity string `json:"rarity"`
	// Pulls in this pack since the rarity was last given.
	Counter int32 `json:"counter"`
	// The rarity is guaranteed once counter reaches this.
	Threshold int32 `json:"threshold"`
}

// @Response 200
type findPityResponse []findPityResponseItem

// @Summary Get my pity counters in a pack
func (h Handler) FindPity(c *gin.Context) {
	var uri findPityUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	pity, codeErr := h.service.Pack.FindPity(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uuid.MustParse(uri.ID))
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	out := make(findPityResponse, len(pity))
	for i, p := range pity {
		out[i] = findPityResponseItem(p)
	}
	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(out))
}

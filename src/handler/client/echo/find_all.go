package echo

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type findAllResponse struct {
	Echoes []model.EchoResponse `json:"echoes"`
	// Each pick costs one.
	Tickets int32 `json:"tickets"`
	// Free tickets add up to this many; earned ones can go above it.
	MaxFreeTickets int32 `json:"max_free_tickets"`
	// When the next free ticket comes; null while the player has too many for it to add up.
	NextTicketAt *time.Time `json:"next_ticket_at"`
}

// @Summary List echoes
// @Description The five daily packs, then packs other players opened in the last 24 hours, newest first.
func (h Handler) FindAll(c *gin.Context) {
	list, codeErr := h.service.Pack.FindEchoes(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findAllResponse{
		Echoes:         model.EchoResponse{}.ListService(list.Echoes),
		Tickets:        list.Tickets,
		MaxFreeTickets: modelx.MaxFreeEchoTickets,
		NextTicketAt:   list.NextTicketAt,
	}))
}

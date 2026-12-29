package challenge

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/response"
)

type setAnimeResponse struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

type setResponse struct {
	// The code of its challenge.
	Code  string `json:"code"`
	Title string `json:"title"`
	// frame, cover or picture, for one that gives more than its title.
	Gives *string `json:"gives"`
	// null when its cards come from more than one anime.
	Anime *setAnimeResponse `json:"anime"`
	// How many cards it takes.
	Size int `json:"size"`
	// How many of its cards the player has.
	Owned    int  `json:"owned"`
	IsSolved bool `json:"is_solved"`
	// Names of cards that the player paid to know.
	Hints   []string `json:"hints"`
	CanHint bool     `json:"can_hint"`
}

// @Response 200
type findSetsResponse struct {
	// In coins.
	HintPrice int32         `json:"hint_price"`
	Sets      []setResponse `json:"sets"`
}

// @Summary List the sets of cards that can be combined
// @Description Says nothing about which cards belong to them.
func (h Handler) FindSets(c *gin.Context) {
	payload, codeErr := h.service.Challenge.FindSets(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	out := findSetsResponse{HintPrice: payload.HintPrice, Sets: make([]setResponse, len(payload.Sets))}
	for i, set := range payload.Sets {
		out.Sets[i] = setResponse{Code: set.Code, Title: set.Title, Size: set.Size, Owned: set.Owned, IsSolved: set.IsSolved, Hints: append([]string{}, set.Hints...), CanHint: set.CanHint}
		if set.Gives != "" {
			out.Sets[i].Gives = &set.Gives
		}
		if set.Anime != nil {
			out.Sets[i].Anime = &setAnimeResponse{ID: set.Anime.ID, Title: set.Anime.Title}
		}
	}
	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(out))
}

package anime

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	animeservice "github.com/zakiverse/zakiverse-api/src/service/anime"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ImageLinkInvalid,
	code.AnimeAlreadyExists,
}

// @Request
type createOneRequest struct {
	MalID      int32   `json:"mal_id" validate:"required"`
	Title      string  `json:"title" validate:"required,max=255"`
	Synopsis   string  `json:"synopsis"`
	CoverImage *string `json:"cover_image" validate:"omitempty,max=500"`
}

// @Response 201
type createOneResponse struct {
	model.AnimeResponse
}

// @Summary Create an anime
// @Tag Admin / Anime
func (h Handler) CreateOne(c *gin.Context) {
	var request createOneRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	created, codeErr := h.service.Anime.CreateOne(c.Request.Context(), animeservice.CreateOneParam{
		MalID:      request.MalID,
		Title:      request.Title,
		Synopsis:   request.Synopsis,
		CoverImage: request.CoverImage,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(createOneResponse{}.FromModel(created)))
}

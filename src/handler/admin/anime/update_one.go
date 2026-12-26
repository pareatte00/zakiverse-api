package anime

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	animeservice "github.com/zakiverse/zakiverse-api/src/service/anime"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ImageLinkInvalid,
	code.ModelNotFound,
}

// @Uri
type updateOneUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type updateOneRequest struct {
	Title      string  `json:"title" validate:"omitempty,min=1,max=255"`
	Synopsis   string  `json:"synopsis"`
	CoverImage *string `json:"cover_image" validate:"omitempty,max=500"`
}

// @Response 200
type updateOneResponse struct {
	model.AnimeResponse
}

// @Summary Update an anime
// @Tag Admin / Anime
func (h Handler) UpdateOne(c *gin.Context) {
	var uri updateOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request updateOneRequest
	if !binder.ShouldBindBufferedJson(c, &request) {
		return
	}

	updated, codeErr := h.service.Anime.UpdateOne(c.Request.Context(), uuid.MustParse(uri.ID), animeservice.UpdateOneParam{
		Title:      binder.JsonOpt(c, "title", request.Title),
		Synopsis:   binder.JsonOpt(c, "synopsis", request.Synopsis),
		CoverImage: binder.JsonOpt(c, "cover_image", request.CoverImage),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(updateOneResponse{}.FromModel(updated)))
}

package anime

import (
	"context"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	MalID      int32
	Title      string
	Synopsis   string
	CoverImage *string
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) (row modelx.Anime, err error) {
	stmt := Anime.INSERT(
		Anime.MalID,
		Anime.Title,
		Anime.Synopsis,
		Anime.CoverImage,
	).MODEL(model.Anime{
		MalID:      param.MalID,
		Title:      param.Title,
		Synopsis:   param.Synopsis,
		CoverImage: param.CoverImage,
	}).RETURNING(Anime.AllColumns)

	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}

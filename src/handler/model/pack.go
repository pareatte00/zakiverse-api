package model

import (
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
)

type PackResponse struct {
	ID            uuid.UUID         `json:"id"`
	Code          string            `json:"code"`
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	Image         string            `json:"image"`
	NameImage     *string           `json:"name_image"`
	CardsPerPull  int32             `json:"cards_per_pull"`
	SortOrder     int32             `json:"sort_order"`
	Config        modelx.PackConfig `json:"config"`
	PoolID        *uuid.UUID        `json:"pool_id"`
	RotationOrder *int32            `json:"rotation_order"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

func (r PackResponse) FromModel(pack modelx.Pack) PackResponse {
	return PackResponse{
		ID:            pack.ID,
		Code:          pack.Code,
		Name:          pack.Name,
		Description:   pack.Description,
		Image:         pack.Image,
		NameImage:     pack.NameImage,
		CardsPerPull:  pack.CardsPerPull,
		SortOrder:     pack.SortOrder,
		Config:        pack.PackConfig(),
		PoolID:        pack.PoolID,
		RotationOrder: pack.RotationOrder,
		CreatedAt:     pack.CreatedAt,
		UpdatedAt:     pack.UpdatedAt,
	}
}

func (r PackResponse) ListModel(ds []modelx.Pack) []PackResponse {
	out := make([]PackResponse, len(ds))
	for i, d := range ds {
		out[i] = PackResponse{}.FromModel(d)
	}
	return out
}

type PackSummaryResponse struct {
	PackResponse

	TotalCards int64 `json:"total_cards"`
}

func (r PackSummaryResponse) ListModel(ds []packrepo.WithCardCount) []PackSummaryResponse {
	out := make([]PackSummaryResponse, len(ds))
	for i, d := range ds {
		out[i] = PackSummaryResponse{
			PackResponse: PackResponse{}.FromModel(d.Pack),
			TotalCards:   d.TotalCards,
		}
	}
	return out
}

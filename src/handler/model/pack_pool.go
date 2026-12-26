package model

import (
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packpoolservice "github.com/zakiverse/zakiverse-api/src/service/pack_pool"
)

type PackPoolResponse struct {
	ID                uuid.UUID  `json:"id"`
	Name              string     `json:"name"`
	Description       string     `json:"description"`
	Image             *string    `json:"image"`
	BannerType        string     `json:"banner_type"`
	SortOrder         int32      `json:"sort_order"`
	IsActive          bool       `json:"is_active"`
	OpenAt            *time.Time `json:"open_at"`
	CloseAt           *time.Time `json:"close_at"`
	ActiveCount       int32      `json:"active_count"`
	RotationType      string     `json:"rotation_type"`
	RotationDay       *int32     `json:"rotation_day"`
	RotationInterval  int32      `json:"rotation_interval"`
	RotationHour      int32      `json:"rotation_hour"`
	RotationOrderMode string     `json:"rotation_order_mode"`
	NextRotationAt    *time.Time `json:"next_rotation_at"`
	LastRotatedAt     *time.Time `json:"last_rotated_at"`
	PreviewDays       int32      `json:"preview_days"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (r PackPoolResponse) FromModel(pool modelx.PackPool) PackPoolResponse {
	return PackPoolResponse{
		ID:                pool.ID,
		Name:              pool.Name,
		Description:       pool.Description,
		Image:             pool.Image,
		BannerType:        pool.BannerType.String(),
		SortOrder:         pool.SortOrder,
		IsActive:          pool.IsActive,
		OpenAt:            pool.OpenAt,
		CloseAt:           pool.CloseAt,
		ActiveCount:       pool.ActiveCount,
		RotationType:      pool.RotationType.String(),
		RotationDay:       pool.RotationDay,
		RotationInterval:  pool.RotationInterval,
		RotationHour:      pool.RotationHour,
		RotationOrderMode: pool.RotationOrderMode.String(),
		NextRotationAt:    pool.NextRotationAt,
		LastRotatedAt:     pool.LastRotatedAt,
		PreviewDays:       pool.PreviewDays,
		CreatedAt:         pool.CreatedAt,
		UpdatedAt:         pool.UpdatedAt,
	}
}

func (r PackPoolResponse) ListModel(ds []modelx.PackPool) []PackPoolResponse {
	out := make([]PackPoolResponse, len(ds))
	for i, d := range ds {
		out[i] = PackPoolResponse{}.FromModel(d)
	}
	return out
}

type PackPoolDetailResponse struct {
	PackPoolResponse

	// True once the next rotation is close enough to preview (see next-packs).
	HasPreview bool                  `json:"has_preview"`
	Packs      []PackSummaryResponse `json:"packs"`
}

func (r PackPoolDetailResponse) FromService(pool packpoolservice.WithPacks) PackPoolDetailResponse {
	return PackPoolDetailResponse{
		PackPoolResponse: PackPoolResponse{}.FromModel(pool.Pool),
		HasPreview:       pool.HasPreview,
		Packs:            PackSummaryResponse{}.ListModel(pool.Packs),
	}
}

func (r PackPoolDetailResponse) ListService(ds []packpoolservice.WithPacks) []PackPoolDetailResponse {
	out := make([]PackPoolDetailResponse, len(ds))
	for i, d := range ds {
		out[i] = PackPoolDetailResponse{}.FromService(d)
	}
	return out
}

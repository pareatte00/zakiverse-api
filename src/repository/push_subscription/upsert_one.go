package pushsubscription

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type UpsertOneParam struct {
	UserID   uuid.UUID
	Endpoint string
	P256dh   string
	Auth     string
}

// UpsertOne saves a browser. One that somebody else signed in on before now
// belongs to this player.
func (r *Repository) UpsertOne(ctx context.Context, param UpsertOneParam) error {
	_, err := PushSubscription.INSERT(PushSubscription.UserID, PushSubscription.Endpoint, PushSubscription.P256dh, PushSubscription.Auth).
		MODEL(model.PushSubscription{UserID: param.UserID, Endpoint: param.Endpoint, P256dh: param.P256dh, Auth: param.Auth}).
		ON_CONFLICT(PushSubscription.Endpoint).DO_UPDATE(postgres.SET(
		PushSubscription.UserID.SET(PushSubscription.EXCLUDED.UserID),
		PushSubscription.P256dh.SET(PushSubscription.EXCLUDED.P256dh),
		PushSubscription.Auth.SET(PushSubscription.EXCLUDED.Auth),
	)).ExecContext(ctx, r.db)
	return trace.Wrap(err)
}

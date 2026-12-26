package mcpoauth

import (
	"context"
	"errors"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
	"github.com/lib/pq"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) CreateClient(ctx context.Context, name string, redirectURIs []string) (client modelx.McpClient, err error) {
	stmt := McpClient.INSERT(McpClient.Name, McpClient.RedirectUris).
		VALUES(name, pq.StringArray(redirectURIs)).
		RETURNING(McpClient.AllColumns)
	if err := stmt.QueryContext(ctx, r.db, &client); err != nil {
		return client, trace.Wrap(err)
	}
	return client, nil
}

func (r *Repository) FindClient(ctx context.Context, id uuid.UUID) (client modelx.McpClient, found bool, err error) {
	stmt := postgres.SELECT(McpClient.AllColumns).
		FROM(McpClient).
		WHERE(McpClient.ID.EQ(postgres.UUID(id)))
	err = stmt.QueryContext(ctx, r.db, &client)
	if errors.Is(err, qrm.ErrNoRows) {
		return client, false, nil
	}
	if err != nil {
		return client, false, trace.Wrap(err)
	}
	return client, true, nil
}

// MarkClientApproved keeps the registration after its connections are gone.
func (r *Repository) MarkClientApproved(ctx context.Context, id uuid.UUID, now time.Time) error {
	_, err := McpClient.UPDATE(McpClient.ApprovedAt).SET(now).
		WHERE(McpClient.ID.EQ(postgres.UUID(id))).
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}

// DeleteUnusedClients drops registrations older than before that no admin ever
// approved and that have no request open.
func (r *Repository) DeleteUnusedClients(ctx context.Context, before time.Time) error {
	_, err := McpClient.DELETE().
		WHERE(
			McpClient.CreatedAt.LT(postgres.TimestampzT(before)).
				AND(McpClient.ApprovedAt.IS_NULL()).
				AND(postgres.NOT(postgres.EXISTS(
					postgres.SELECT(postgres.Int(1)).FROM(McpGrant).WHERE(McpGrant.ClientID.EQ(McpClient.ID)),
				))),
		).
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}

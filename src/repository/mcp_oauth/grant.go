package mcpoauth

import (
	"context"
	"errors"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateGrantParam struct {
	ClientID         uuid.UUID
	RedirectURI      string
	CodeChallenge    string
	State            string
	Resource         string
	RequestExpiresAt time.Time
}

func (r *Repository) CreateGrant(ctx context.Context, param CreateGrantParam) (uuid.UUID, error) {
	stmt := McpGrant.INSERT(
		McpGrant.ClientID, McpGrant.RedirectURI, McpGrant.CodeChallenge,
		McpGrant.State, McpGrant.Resource, McpGrant.RequestExpiresAt,
	).
		VALUES(param.ClientID, param.RedirectURI, param.CodeChallenge, param.State, param.Resource, param.RequestExpiresAt).
		RETURNING(McpGrant.ID)
	var row struct {
		ID uuid.UUID `alias:"mcp_grant.id"`
	}
	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return uuid.Nil, trace.Wrap(err)
	}
	return row.ID, nil
}

func (r *Repository) FindGrant(ctx context.Context, id uuid.UUID) (modelx.McpGrant, bool, error) {
	return r.findGrant(ctx, McpGrant.ID.EQ(postgres.UUID(id)))
}

func (r *Repository) FindGrantByCodeHash(ctx context.Context, hash string) (modelx.McpGrant, bool, error) {
	return r.findGrant(ctx, McpGrant.CodeHash.EQ(postgres.String(hash)))
}

func (r *Repository) FindGrantByAccessHash(ctx context.Context, hash string) (modelx.McpGrant, bool, error) {
	return r.findGrant(ctx, McpGrant.AccessHash.EQ(postgres.String(hash)))
}

func (r *Repository) FindGrantByRefreshHash(ctx context.Context, hash string) (modelx.McpGrant, bool, error) {
	return r.findGrant(ctx, McpGrant.RefreshHash.EQ(postgres.String(hash)))
}

func (r *Repository) findGrant(ctx context.Context, where postgres.BoolExpression) (grant modelx.McpGrant, found bool, err error) {
	stmt := postgres.SELECT(McpGrant.AllColumns).FROM(McpGrant).WHERE(where)
	err = stmt.QueryContext(ctx, r.db, &grant)
	if errors.Is(err, qrm.ErrNoRows) {
		return grant, false, nil
	}
	if err != nil {
		return grant, false, trace.Wrap(err)
	}
	return grant, true, nil
}

// ApproveGrant attaches the admin and a fresh code to a pending request. Only
// the first approval of an unexpired, unapproved request wins.
func (r *Repository) ApproveGrant(ctx context.Context, id, accountID uuid.UUID, codeHash string, now time.Time) (bool, error) {
	stmt := McpGrant.UPDATE(McpGrant.AccountID, McpGrant.CodeHash, McpGrant.ApprovedAt).
		SET(accountID, codeHash, now).
		WHERE(
			McpGrant.ID.EQ(postgres.UUID(id)).
				AND(McpGrant.AccountID.IS_NULL()).
				AND(McpGrant.RequestExpiresAt.GT(postgres.TimestampzT(now))),
		)
	return affectedOne(stmt.ExecContext(ctx, r.db))
}

type Tokens struct {
	AccessHash       string
	AccessExpiresAt  time.Time
	RefreshHash      string
	RefreshExpiresAt time.Time
}

// RedeemCode swaps an unredeemed code for tokens; a code works once.
func (r *Repository) RedeemCode(ctx context.Context, id uuid.UUID, codeHash string, t Tokens, now time.Time) (bool, error) {
	stmt := McpGrant.UPDATE(
		McpGrant.CodeHash,
		McpGrant.AccessHash, McpGrant.AccessExpiresAt,
		McpGrant.RefreshHash, McpGrant.RefreshExpiresAt,
		McpGrant.LastUsedAt,
	).
		SET(
			postgres.NULL,
			t.AccessHash, t.AccessExpiresAt,
			t.RefreshHash, t.RefreshExpiresAt,
			now,
		).
		WHERE(McpGrant.ID.EQ(postgres.UUID(id)).AND(McpGrant.CodeHash.EQ(postgres.String(codeHash))))
	return affectedOne(stmt.ExecContext(ctx, r.db))
}

// RotateTokens replaces both tokens; the refresh token presented must still be the current one.
func (r *Repository) RotateTokens(ctx context.Context, id uuid.UUID, refreshHash string, t Tokens, now time.Time) (bool, error) {
	stmt := McpGrant.UPDATE(
		McpGrant.AccessHash, McpGrant.AccessExpiresAt,
		McpGrant.RefreshHash, McpGrant.RefreshExpiresAt,
		McpGrant.LastUsedAt,
	).
		SET(
			t.AccessHash, t.AccessExpiresAt,
			t.RefreshHash, t.RefreshExpiresAt,
			now,
		).
		WHERE(McpGrant.ID.EQ(postgres.UUID(id)).AND(McpGrant.RefreshHash.EQ(postgres.String(refreshHash))))
	return affectedOne(stmt.ExecContext(ctx, r.db))
}

func (r *Repository) TouchGrant(ctx context.Context, id uuid.UUID, now time.Time) error {
	_, err := McpGrant.UPDATE(McpGrant.LastUsedAt).SET(now).
		WHERE(McpGrant.ID.EQ(postgres.UUID(id))).
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}

// DeleteAccountGrant disconnects one of the admin's own connections.
func (r *Repository) DeleteAccountGrant(ctx context.Context, id, accountID uuid.UUID) (bool, error) {
	stmt := McpGrant.DELETE().
		WHERE(McpGrant.ID.EQ(postgres.UUID(id)).AND(McpGrant.AccountID.EQ(postgres.UUID(accountID))))
	return affectedOne(stmt.ExecContext(ctx, r.db))
}

// DeleteExpiredGrants drops requests nobody finished in time and connections whose refresh token lapsed.
func (r *Repository) DeleteExpiredGrants(ctx context.Context, now time.Time) error {
	at := postgres.TimestampzT(now)
	_, err := McpGrant.DELETE().
		WHERE(
			McpGrant.AccessHash.IS_NULL().AND(McpGrant.RequestExpiresAt.LT(at)).
				OR(McpGrant.RefreshExpiresAt.LT(at)),
		).
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}

type Connection struct {
	ID               uuid.UUID
	ClientName       string
	CreatedAt        time.Time
	ApprovedAt       *time.Time
	LastUsedAt       *time.Time
	RefreshExpiresAt *time.Time
}

// FindAccountConnections lists the admin's live connections, newest first.
func (r *Repository) FindAccountConnections(ctx context.Context, accountID uuid.UUID) ([]Connection, error) {
	stmt := postgres.SELECT(
		McpGrant.ID.AS("id"),
		McpClient.Name.AS("client_name"),
		McpGrant.CreatedAt.AS("created_at"),
		McpGrant.ApprovedAt.AS("approved_at"),
		McpGrant.LastUsedAt.AS("last_used_at"),
		McpGrant.RefreshExpiresAt.AS("refresh_expires_at"),
	).
		FROM(McpGrant.INNER_JOIN(McpClient, McpClient.ID.EQ(McpGrant.ClientID))).
		WHERE(McpGrant.AccountID.EQ(postgres.UUID(accountID)).AND(McpGrant.AccessHash.IS_NOT_NULL())).
		ORDER_BY(McpGrant.CreatedAt.DESC())

	var rows []struct {
		ID               uuid.UUID
		ClientName       string
		CreatedAt        time.Time
		ApprovedAt       *time.Time
		LastUsedAt       *time.Time
		RefreshExpiresAt *time.Time
	}
	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	out := make([]Connection, 0, len(rows))
	for _, row := range rows {
		out = append(out, Connection(row))
	}
	return out, nil
}

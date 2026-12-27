package mcpoauth

import (
	"context"
	"time"

	"github.com/google/uuid"
	mcppendingchange "github.com/zakiverse/zakiverse-api/src/repository/mcp_pending_change"
)

// Long enough to read a plan and answer.
const pendingTTL = time.Hour

// PendingChanges holds the changes one admin's AI client prepared until the
// admin agrees to them.
type PendingChanges struct {
	service   *Service
	accountID uuid.UUID
}

func (s *Service) PendingChanges(accountID uuid.UUID) PendingChanges {
	return PendingChanges{service: s, accountID: accountID}
}

func (p PendingChanges) Put(ctx context.Context, data []byte) (id string, expiresAt time.Time, err error) {
	repo := p.service.repository.McpPendingChange
	now := p.service.now()
	if err := repo.DeleteExpired(ctx, now); err != nil {
		return "", time.Time{}, err
	}
	row, err := repo.CreateOne(ctx, mcppendingchange.CreateOneParam{
		AccountID: p.accountID,
		Data:      string(data),
		ExpiresAt: now.Add(pendingTTL),
	})
	return row.ID.String(), row.ExpiresAt, err
}

func (p PendingChanges) Take(ctx context.Context, id string) (data []byte, found bool, err error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return nil, false, nil
	}
	row, found, err := p.service.repository.McpPendingChange.TakeOne(ctx, parsed, p.accountID, p.service.now())
	return []byte(row.Data), found, err
}

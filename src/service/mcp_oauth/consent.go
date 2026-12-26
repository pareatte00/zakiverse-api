package mcpoauth

import (
	"context"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	mcpoauthrepo "github.com/zakiverse/zakiverse-api/src/repository/mcp_oauth"
)

type Request struct {
	ID          uuid.UUID
	ClientName  string
	RedirectURI string
	ExpiresAt   time.Time
	// DenyURL sends the browser back to the client with error=access_denied.
	DenyURL string
}

// pendingGrant finds a request the admin can still approve.
func (s *Service) pendingGrant(ctx context.Context, id uuid.UUID) (modelx.McpGrant, code.I) {
	grant, found, err := s.repository.McpOAuth.FindGrant(ctx, id)
	if err != nil {
		return grant, code.HttpInternalServerError.Err().WithError(err)
	}
	if !found || grant.AccountID != nil || !s.now().Before(grant.RequestExpiresAt) {
		return grant, code.McpRequestNotFound.Err()
	}
	return grant, code.OK()
}

func (s *Service) FindRequest(ctx context.Context, id uuid.UUID) (Request, code.I) {
	grant, codeErr := s.pendingGrant(ctx, id)
	if !codeErr.OK() {
		return Request{}, codeErr
	}
	client, found, err := s.repository.McpOAuth.FindClient(ctx, grant.ClientID)
	if err != nil {
		return Request{}, code.HttpInternalServerError.Err().WithError(err)
	}
	if !found {
		return Request{}, code.McpRequestNotFound.Err()
	}
	return Request{
		ID:          grant.ID,
		ClientName:  client.Name,
		RedirectURI: grant.RedirectURI,
		ExpiresAt:   grant.RequestExpiresAt,
		DenyURL:     errorRedirect(grant.RedirectURI, grant.State, "access_denied", "the admin declined"),
	}, code.OK()
}

// Approve binds the signed-in admin to the request and returns the client
// redirect that carries the one-time code.
func (s *Service) Approve(ctx context.Context, requestID, accountID uuid.UUID) (string, code.I) {
	grant, codeErr := s.pendingGrant(ctx, requestID)
	if !codeErr.OK() {
		return "", codeErr
	}
	authCode, err := newToken("zkmc_")
	if err != nil {
		return "", code.HttpInternalServerError.Err().WithError(err)
	}
	var ok bool
	err = s.repository.TxFunc(ctx, func(tx *repository.Repository) error {
		var err error
		if ok, err = tx.McpOAuth.ApproveGrant(ctx, grant.ID, accountID, hashToken(authCode), s.now()); err != nil || !ok {
			return err
		}
		return tx.McpOAuth.MarkClientApproved(ctx, grant.ClientID, s.now())
	})
	if err != nil {
		return "", code.HttpInternalServerError.Err().WithError(err)
	}
	if !ok {
		return "", code.McpRequestNotFound.Err()
	}
	return withQuery(grant.RedirectURI, url.Values{"code": {authCode}}, grant.State), code.OK()
}

func (s *Service) FindConnections(ctx context.Context, accountID uuid.UUID) ([]mcpoauthrepo.Connection, code.I) {
	rows, err := s.repository.McpOAuth.FindAccountConnections(ctx, accountID)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(err)
	}
	return rows, code.OK()
}

// Disconnect deletes one of the admin's connections; its tokens stop working at once.
func (s *Service) Disconnect(ctx context.Context, id, accountID uuid.UUID) code.I {
	ok, err := s.repository.McpOAuth.DeleteAccountGrant(ctx, id, accountID)
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(err)
	}
	if !ok {
		return code.McpConnectionNotFound.Err()
	}
	return code.OK()
}

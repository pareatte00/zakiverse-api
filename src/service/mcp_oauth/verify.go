package mcpoauth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/adminmcp"
	jwtutil "github.com/zakiverse/zakiverse-api/util/jwt"
)

// ErrInvalidToken means the access token is unknown, expired or disconnected.
var ErrInvalidToken = errors.New("invalid or expired access token")

type Session struct {
	AccountID uuid.UUID
	ExpiresAt time.Time
	// Auth signs the admin's API calls. AuthFirebase reads the account and its role
	// from the database, so a demoted admin loses access on the next call.
	Auth adminmcp.SystemAuth
}

func (s *Service) Verify(ctx context.Context, accessToken string) (Session, error) {
	grant, found, err := s.repository.McpOAuth.FindGrantByAccessHash(ctx, hashToken(accessToken))
	if err != nil {
		return Session{}, err
	}
	now := s.now()
	if !found || grant.AccountID == nil || grant.AccessExpiresAt == nil || !now.Before(*grant.AccessExpiresAt) {
		return Session{}, ErrInvalidToken
	}
	apiToken, err := jwtutil.Generate(jwtutil.GenerateParam{
		AccountId:     *grant.AccountID,
		Secret:        s.jwtSecret,
		ExpiryMinutes: callTokenMinutes,
	})
	if err != nil {
		return Session{}, err
	}
	if grant.LastUsedAt == nil || now.Sub(*grant.LastUsedAt) > touchEvery {
		if err := s.repository.McpOAuth.TouchGrant(ctx, grant.ID, now); err != nil {
			return Session{}, err
		}
	}
	return Session{
		AccountID: *grant.AccountID,
		ExpiresAt: *grant.AccessExpiresAt,
		Auth:      adminmcp.SystemAuth{AccessToken: apiToken, SystemKey: s.systemKey},
	}, nil
}

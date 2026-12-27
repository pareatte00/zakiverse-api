package account

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	accountrepo "github.com/zakiverse/zakiverse-api/src/repository/account"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

const (
	googleProvider  = "google.com"
	maxAvatarLength = 255
	emailUniqueName = "account_email_unique"
)

// LoginWithFirebase logs in the account behind a Firebase ID token. A Google
// sign-in seen for the first time creates one. The username is random: the
// player's Google name and address stay private.
func (s *Service) LoginWithFirebase(ctx context.Context, tokenId string) (modelx.Account, code.I) {
	token, err := s.outbound.Firebase.Auth.VerifyIDToken(ctx, tokenId)
	if err != nil {
		return modelx.Account{}, code.AuthInvalidToken.Err().WithError(trace.Wrap(err))
	}

	account, codeErr := s.FindOneByFirebaseUID(ctx, token.UID)
	if codeErr.Code() != code.ModelNotFound {
		return account, codeErr
	}

	email, _ := token.Claims["email"].(string)
	verified, _ := token.Claims["email_verified"].(bool)
	if token.Firebase.SignInProvider != googleProvider || email == "" || !verified {
		return modelx.Account{}, code.AuthInvalidToken.Err()
	}

	var avatar *string
	if picture, _ := token.Claims["picture"].(string); picture != "" && len(picture) <= maxAvatarLength {
		avatar = &picture
	}
	username, err := randomUsername()
	if err != nil {
		return modelx.Account{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	account, err = s.repository.Account.CreateOne(ctx, accountrepo.CreateOneParam{
		FirebaseUID: token.UID,
		Username:    username,
		Email:       email,
		Avatar:      avatar,
	})
	if pgerror.IsUniqueViolation(err) {
		// A second request of the same first login may have created it, and
		// Postgres can name any of the constraints the two rows share.
		if existing, codeErr := s.FindOneByFirebaseUID(ctx, token.UID); codeErr.Code() != code.ModelNotFound {
			return existing, codeErr
		}
	}
	if err != nil {
		return modelx.Account{}, saveError(err)
	}
	return account, code.OK()
}

// saveError maps a failed account write. An email already in use is never linked
// automatically: Discord addresses may be unverified, so linking by email could
// hand one person's account to another.
func saveError(err error) code.I {
	if !pgerror.IsUniqueViolation(err) {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if pgerror.ConstraintName(err) == emailUniqueName {
		return code.AuthEmailTaken.Err().WithError(err)
	}
	return code.DbConstraintUnique.Err().WithFields(validator.FieldError{
		Field: pgerror.ConstraintName(err),
	}).WithError(err)
}

func randomUsername() (string, error) {
	b := make([]byte, 5)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "player_" + hex.EncodeToString(b), nil
}

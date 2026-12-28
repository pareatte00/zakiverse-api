package account

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"

	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	accountrepo "github.com/zakiverse/zakiverse-api/src/repository/account"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

const (
	googleProvider = "google.com"
	// Accounts from when Discord was a way to sign in.
	discordUIDPrefix = "dc_"
	emailUniqueName  = "account_email_unique"
)

// LoginWithFirebase logs in the account behind the Firebase ID token of a Google
// sign-in, if its email is on the whitelist. The first one creates the account,
// or takes over the old Discord account with the same email. A new username is
// random: the player's Google name, address and photo stay private.
func (s *Service) LoginWithFirebase(ctx context.Context, tokenId string) (modelx.Account, code.I) {
	token, err := s.outbound.Firebase.Auth.VerifyIDToken(ctx, tokenId)
	if err != nil {
		return modelx.Account{}, code.AuthInvalidToken.Err().WithError(trace.Wrap(err))
	}

	email, _ := token.Claims["email"].(string)
	verified, _ := token.Claims["email_verified"].(bool)
	if token.Firebase.SignInProvider != googleProvider || email == "" || !verified {
		return modelx.Account{}, code.AuthInvalidToken.Err()
	}
	if !s.config.Auth.IsEmailAllowed(email) {
		return modelx.Account{}, code.AuthEmailNotAllowed.Err()
	}

	account, codeErr := s.FindOneByFirebaseUID(ctx, token.UID)
	if codeErr.Code() != code.ModelNotFound {
		return account, codeErr
	}
	account, isMoved, err := s.moveDiscordAccount(ctx, token.UID, email)
	if err != nil {
		return modelx.Account{}, saveError(err)
	}
	if isMoved {
		return account, code.OK()
	}

	username, err := randomUsername()
	if err != nil {
		return modelx.Account{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	account, err = s.repository.Account.CreateOne(ctx, accountrepo.CreateOneParam{
		FirebaseUID: token.UID,
		Username:    username,
		Email:       email,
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

// moveDiscordAccount gives an old Discord account to the Google sign-in with the
// same email. Google has verified that email, and nobody can sign in with
// Discord any more, so the account has one owner from then on.
func (s *Service) moveDiscordAccount(ctx context.Context, firebaseUID, email string) (account modelx.Account, isMoved bool, err error) {
	account, found, err := s.repository.Account.FindOneByEmail(ctx, email)
	if err != nil {
		return modelx.Account{}, false, trace.Wrap(err)
	}
	if !found || !strings.HasPrefix(account.FirebaseUID, discordUIDPrefix) {
		return modelx.Account{}, false, nil
	}
	return s.repository.Account.UpdateOne(ctx, account.ID, modelx.AccountPatch{FirebaseUID: opt.Defined(firebaseUID)})
}

// saveError maps a failed account write.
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

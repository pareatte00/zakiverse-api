package account

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/outbound/discord"
	accountrepo "github.com/zakiverse/zakiverse-api/src/repository/account"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type LoginWithDiscordPayload struct {
	// CustomTokenId is what the client trades for a Firebase session.
	CustomTokenId string
	Account       modelx.Account
}

// LoginWithDiscord trades a Discord OAuth code for a Firebase custom token,
// creating the account on first login and refreshing its Discord details after
// that. Firebase has no Discord sign-in of its own, so the API vouches for it;
// Firebase adds its user when the client first uses the token.
func (s *Service) LoginWithDiscord(ctx context.Context, discordCode string) (LoginWithDiscordPayload, code.I) {
	token, err := s.outbound.Discord.ExchangeCode(ctx, discord.ExchangeCodeParam{
		ClientId:     s.credential.DiscordClientId,
		ClientSecret: s.credential.DiscordClientSecret,
		RedirectURI:  s.config.Auth.DiscordRedirectUri,
		Code:         discordCode,
	})
	if err != nil {
		return LoginWithDiscordPayload{}, code.AccountDiscordAuthFailed.Err().WithError(trace.Wrap(err))
	}

	user, err := s.outbound.Discord.GetUser(ctx, token.AccessToken)
	if err != nil {
		return LoginWithDiscordPayload{}, code.AccountDiscordAuthFailed.Err().WithError(trace.Wrap(err))
	}

	account, codeErr := s.syncDiscordAccount(ctx, user)
	if !codeErr.OK() {
		return LoginWithDiscordPayload{}, codeErr
	}

	customToken, err := s.outbound.Firebase.Auth.CustomToken(ctx, account.FirebaseUID)
	if err != nil {
		return LoginWithDiscordPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return LoginWithDiscordPayload{CustomTokenId: customToken, Account: account}, code.OK()
}

func (s *Service) syncDiscordAccount(ctx context.Context, user discord.User) (modelx.Account, code.I) {
	var avatar *string
	if user.Avatar != "" {
		avatar = &user.Avatar
	}

	account, found, err := s.repository.Account.FindOneByDiscordId(ctx, user.ID)
	if err != nil {
		return modelx.Account{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	if found {
		account, _, err = s.repository.Account.UpdateOne(ctx, account.ID, modelx.AccountPatch{
			Username: opt.Defined(user.Username),
			Email:    opt.Defined(user.Email),
			Avatar:   opt.Defined(avatar),
		})
	} else {
		account, err = s.repository.Account.CreateOne(ctx, accountrepo.CreateOneParam{
			FirebaseUID: firebaseUIDFromDiscordID(user.ID),
			DiscordID:   &user.ID,
			Username:    user.Username,
			Email:       user.Email,
			Avatar:      avatar,
		})
	}
	if err != nil {
		return modelx.Account{}, saveError(err)
	}
	return account, code.OK()
}

// firebaseUIDFromDiscordID must stay as it is: the migration that added
// account.firebase_uid filled existing rows with the same formula.
func firebaseUIDFromDiscordID(discordID string) string {
	sum := sha256.Sum256([]byte("discord:" + discordID))
	return "dc_" + hex.EncodeToString(sum[:13])
}

package account

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/outbound/discord"
	accountrepo "github.com/zakiverse/zakiverse-api/src/repository/account"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	jwtutil "github.com/zakiverse/zakiverse-api/util/jwt"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type LoginWithDiscordPayload struct {
	AccessToken string
}

// LoginWithDiscord trades a Discord OAuth code for an access token, creating
// the account on first login and refreshing its Discord details after that.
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

	accessToken, err := jwtutil.Generate(jwtutil.GenerateParam{
		AccountId:     account.ID,
		Username:      account.Username,
		Role:          account.Role,
		Secret:        s.credential.JwtSecret,
		ExpiryMinutes: s.config.Auth.AccessTokenExpiryMin,
	})
	if err != nil {
		return LoginWithDiscordPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return LoginWithDiscordPayload{AccessToken: accessToken}, code.OK()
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
			DiscordID: user.ID,
			Username:  user.Username,
			Email:     user.Email,
			Avatar:    avatar,
		})
	}
	if pgerror.IsUniqueViolation(err) {
		return modelx.Account{}, code.DbConstraintUnique.Err().WithFields(validator.FieldError{
			Field: pgerror.ConstraintName(err),
		}).WithError(err)
	}
	if err != nil {
		return modelx.Account{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return account, code.OK()
}

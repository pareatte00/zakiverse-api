package firebase

import (
	"context"

	fb "firebase.google.com/go/v4"
	fbauth "firebase.google.com/go/v4/auth"
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
	"google.golang.org/api/option"
)

type Client struct {
	Auth *fbauth.Client
}

func New(conf config.ConfigConstant) *Client {
	var (
		fbConfig *fb.Config
		opts     []option.ClientOption
	)
	if conf.Outbound.Firebase.AuthEmulatorHost != "" {
		// The SDK reads FIREBASE_AUTH_EMULATOR_HOST itself; the emulator has no service account.
		fbConfig = &fb.Config{ProjectID: conf.Outbound.Firebase.ProjectId}
		opts = append(opts, option.WithoutAuthentication())
	} else {
		opts = append(opts, option.WithAuthCredentialsFile(option.ServiceAccount, conf.Outbound.Firebase.CredentialPath))
	}

	app, err := fb.NewApp(context.Background(), fbConfig, opts...)
	if err != nil {
		logger.Fatal("Failed to init firebase app", logger.Field(cst.LoggerKeyError, err))
	}
	auth, err := app.Auth(context.Background())
	if err != nil {
		logger.Fatal("Failed to init firebase auth client", logger.Field(cst.LoggerKeyError, err))
	}
	return &Client{Auth: auth}
}

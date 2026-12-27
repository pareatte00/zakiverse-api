package repository

import (
	"context"
	"database/sql"

	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/repository/account"
	adminchange "github.com/zakiverse/zakiverse-api/src/repository/admin_change"
	"github.com/zakiverse/zakiverse-api/src/repository/anime"
	"github.com/zakiverse/zakiverse-api/src/repository/card"
	cardtag "github.com/zakiverse/zakiverse-api/src/repository/card_tag"
	checkinplan "github.com/zakiverse/zakiverse-api/src/repository/check_in_plan"
	mcpoauth "github.com/zakiverse/zakiverse-api/src/repository/mcp_oauth"
	mcppendingchange "github.com/zakiverse/zakiverse-api/src/repository/mcp_pending_change"
	"github.com/zakiverse/zakiverse-api/src/repository/pack"
	packcard "github.com/zakiverse/zakiverse-api/src/repository/pack_card"
	packpool "github.com/zakiverse/zakiverse-api/src/repository/pack_pool"
	"github.com/zakiverse/zakiverse-api/src/repository/permission"
	userbalance "github.com/zakiverse/zakiverse-api/src/repository/user_balance"
	usercard "github.com/zakiverse/zakiverse-api/src/repository/user_card"
	usercheckin "github.com/zakiverse/zakiverse-api/src/repository/user_check_in"
	userpackpity "github.com/zakiverse/zakiverse-api/src/repository/user_pack_pity"
	userprofile "github.com/zakiverse/zakiverse-api/src/repository/user_profile"
	userpullhistory "github.com/zakiverse/zakiverse-api/src/repository/user_pull_history"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type Dependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Database   *sql.DB
}

type Repository struct {
	config     config.ConfigConstant
	credential config.ConfigCredential
	db         *sql.DB

	Account          *account.Repository
	AdminChange      *adminchange.Repository
	Anime            *anime.Repository
	Card             *card.Repository
	CardTag          *cardtag.Repository
	CheckInPlan      *checkinplan.Repository
	McpOAuth         *mcpoauth.Repository
	McpPendingChange *mcppendingchange.Repository
	Pack             *pack.Repository
	PackCard         *packcard.Repository
	PackPool         *packpool.Repository
	Permission       *permission.Repository
	UserBalance      *userbalance.Repository
	UserCard         *usercard.Repository
	UserCheckIn      *usercheckin.Repository
	UserPackPity     *userpackpity.Repository
	UserProfile      *userprofile.Repository
	UserPullHistory  *userpullhistory.Repository
}

func New(d Dependency) *Repository {
	return &Repository{
		config:     d.Config,
		credential: d.Credential,
		db:         d.Database,

		Account:          account.New(d.Database),
		AdminChange:      adminchange.New(d.Database),
		Anime:            anime.New(d.Database),
		Card:             card.New(d.Database),
		CardTag:          cardtag.New(d.Database),
		CheckInPlan:      checkinplan.New(d.Database),
		McpOAuth:         mcpoauth.New(d.Database),
		McpPendingChange: mcppendingchange.New(d.Database),
		Pack:             pack.New(d.Database),
		PackCard:         packcard.New(d.Database),
		PackPool:         packpool.New(d.Database),
		Permission:       permission.New(d.Database),
		UserBalance:      userbalance.New(d.Database),
		UserCard:         usercard.New(d.Database),
		UserCheckIn:      usercheckin.New(d.Database),
		UserPackPity:     userpackpity.New(d.Database),
		UserProfile:      userprofile.New(d.Database),
		UserPullHistory:  userpullhistory.New(d.Database),
	}
}

func (r *Repository) Ping(ctx context.Context) error {
	return trace.Wrap(r.db.PingContext(ctx))
}

func (r *Repository) Tx(tx *sql.Tx) *Repository {
	return &Repository{
		config:     r.config,
		credential: r.credential,
		db:         r.db,

		Account:          account.New(tx),
		AdminChange:      adminchange.New(tx),
		Anime:            anime.New(tx),
		Card:             card.New(tx),
		CardTag:          cardtag.New(tx),
		CheckInPlan:      checkinplan.New(tx),
		McpOAuth:         mcpoauth.New(tx),
		McpPendingChange: mcppendingchange.New(tx),
		Pack:             pack.New(tx),
		PackCard:         packcard.New(tx),
		PackPool:         packpool.New(tx),
		Permission:       permission.New(tx),
		UserBalance:      userbalance.New(tx),
		UserCard:         usercard.New(tx),
		UserCheckIn:      usercheckin.New(tx),
		UserPackPity:     userpackpity.New(tx),
		UserProfile:      userprofile.New(tx),
		UserPullHistory:  userpullhistory.New(tx),
	}
}

func (r *Repository) TxFunc(ctx context.Context, fn func(txRepo *Repository) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return trace.Wrap(err)
	}
	defer tx.Rollback()

	if err := fn(r.Tx(tx)); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return trace.Wrap(err)
	}
	return nil
}

func (r *Repository) TxFuncCode(ctx context.Context, fn func(txRepo *Repository) code.I) code.I {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(err)
	}
	defer tx.Rollback()

	if code := fn(r.Tx(tx)); !code.OK() {
		return code
	}
	if err := tx.Commit(); err != nil {
		return code.HttpInternalServerError.Err().WithError(err)
	}

	return code.OK()
}

// ReadTxFuncCode runs a read-only repeatable-read transaction. It is used for
// versioned snapshots whose revision token and rows must come from one database
// snapshot.
func (r *Repository) ReadTxFuncCode(ctx context.Context, fn func(txRepo *Repository) code.I) code.I {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	})
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(err)
	}
	defer tx.Rollback()

	if codeErr := fn(r.Tx(tx)); !codeErr.OK() {
		return codeErr
	}
	if err := tx.Commit(); err != nil {
		return code.HttpInternalServerError.Err().WithError(err)
	}

	return code.OK()
}

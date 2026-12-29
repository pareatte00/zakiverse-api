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
	combineset "github.com/zakiverse/zakiverse-api/src/repository/combine_set"
	"github.com/zakiverse/zakiverse-api/src/repository/echo"
	"github.com/zakiverse/zakiverse-api/src/repository/friendship"
	inboxmessage "github.com/zakiverse/zakiverse-api/src/repository/inbox_message"
	mcpoauth "github.com/zakiverse/zakiverse-api/src/repository/mcp_oauth"
	mcppendingchange "github.com/zakiverse/zakiverse-api/src/repository/mcp_pending_change"
	"github.com/zakiverse/zakiverse-api/src/repository/pack"
	packcard "github.com/zakiverse/zakiverse-api/src/repository/pack_card"
	packpool "github.com/zakiverse/zakiverse-api/src/repository/pack_pool"
	"github.com/zakiverse/zakiverse-api/src/repository/permission"
	pushsubscription "github.com/zakiverse/zakiverse-api/src/repository/push_subscription"
	userbalance "github.com/zakiverse/zakiverse-api/src/repository/user_balance"
	usercard "github.com/zakiverse/zakiverse-api/src/repository/user_card"
	userchallenge "github.com/zakiverse/zakiverse-api/src/repository/user_challenge"
	usercheckin "github.com/zakiverse/zakiverse-api/src/repository/user_check_in"
	usercombinehint "github.com/zakiverse/zakiverse-api/src/repository/user_combine_hint"
	userday "github.com/zakiverse/zakiverse-api/src/repository/user_day"
	userechopick "github.com/zakiverse/zakiverse-api/src/repository/user_echo_pick"
	userinboxmessage "github.com/zakiverse/zakiverse-api/src/repository/user_inbox_message"
	usermissionclaim "github.com/zakiverse/zakiverse-api/src/repository/user_mission_claim"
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
	Echo             *echo.Repository
	Friendship       *friendship.Repository
	InboxMessage     *inboxmessage.Repository
	McpOAuth         *mcpoauth.Repository
	McpPendingChange *mcppendingchange.Repository
	Pack             *pack.Repository
	PackCard         *packcard.Repository
	PackPool         *packpool.Repository
	Permission       *permission.Repository
	PushSubscription *pushsubscription.Repository
	UserBalance      *userbalance.Repository
	UserCard         *usercard.Repository
	UserChallenge    *userchallenge.Repository
	CombineSet       *combineset.Repository
	UserCombineHint  *usercombinehint.Repository
	UserCheckIn      *usercheckin.Repository
	UserDay          *userday.Repository
	UserEchoPick     *userechopick.Repository
	UserInboxMessage *userinboxmessage.Repository
	UserMissionClaim *usermissionclaim.Repository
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
		Echo:             echo.New(d.Database),
		Friendship:       friendship.New(d.Database),
		InboxMessage:     inboxmessage.New(d.Database),
		McpOAuth:         mcpoauth.New(d.Database),
		McpPendingChange: mcppendingchange.New(d.Database),
		Pack:             pack.New(d.Database),
		PackCard:         packcard.New(d.Database),
		PackPool:         packpool.New(d.Database),
		Permission:       permission.New(d.Database),
		PushSubscription: pushsubscription.New(d.Database),
		UserBalance:      userbalance.New(d.Database),
		UserCard:         usercard.New(d.Database),
		UserChallenge:    userchallenge.New(d.Database),
		CombineSet:       combineset.New(d.Database),
		UserCombineHint:  usercombinehint.New(d.Database),
		UserCheckIn:      usercheckin.New(d.Database),
		UserDay:          userday.New(d.Database),
		UserEchoPick:     userechopick.New(d.Database),
		UserInboxMessage: userinboxmessage.New(d.Database),
		UserMissionClaim: usermissionclaim.New(d.Database),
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
		Echo:             echo.New(tx),
		Friendship:       friendship.New(tx),
		InboxMessage:     inboxmessage.New(tx),
		McpOAuth:         mcpoauth.New(tx),
		McpPendingChange: mcppendingchange.New(tx),
		Pack:             pack.New(tx),
		PackCard:         packcard.New(tx),
		PackPool:         packpool.New(tx),
		Permission:       permission.New(tx),
		PushSubscription: pushsubscription.New(tx),
		UserBalance:      userbalance.New(tx),
		UserCard:         usercard.New(tx),
		UserChallenge:    userchallenge.New(tx),
		CombineSet:       combineset.New(tx),
		UserCombineHint:  usercombinehint.New(tx),
		UserCheckIn:      usercheckin.New(tx),
		UserDay:          userday.New(tx),
		UserEchoPick:     userechopick.New(tx),
		UserInboxMessage: userinboxmessage.New(tx),
		UserMissionClaim: usermissionclaim.New(tx),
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

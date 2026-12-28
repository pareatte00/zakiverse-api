package service

import (
	"database/sql"

	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/outbound"
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/src/service/account"
	adminchange "github.com/zakiverse/zakiverse-api/src/service/admin_change"
	"github.com/zakiverse/zakiverse-api/src/service/anime"
	"github.com/zakiverse/zakiverse-api/src/service/card"
	cardtag "github.com/zakiverse/zakiverse-api/src/service/card_tag"
	"github.com/zakiverse/zakiverse-api/src/service/catalog"
	"github.com/zakiverse/zakiverse-api/src/service/challenge"
	checkin "github.com/zakiverse/zakiverse-api/src/service/check_in"
	checkinplan "github.com/zakiverse/zakiverse-api/src/service/check_in_plan"
	"github.com/zakiverse/zakiverse-api/src/service/friend"
	"github.com/zakiverse/zakiverse-api/src/service/inbox"
	mcpoauth "github.com/zakiverse/zakiverse-api/src/service/mcp_oauth"
	"github.com/zakiverse/zakiverse-api/src/service/mission"
	"github.com/zakiverse/zakiverse-api/src/service/monitoring"
	"github.com/zakiverse/zakiverse-api/src/service/pack"
	packpool "github.com/zakiverse/zakiverse-api/src/service/pack_pool"
	"github.com/zakiverse/zakiverse-api/src/service/push"
	userbalance "github.com/zakiverse/zakiverse-api/src/service/user_balance"
	usercard "github.com/zakiverse/zakiverse-api/src/service/user_card"
	userprofile "github.com/zakiverse/zakiverse-api/src/service/user_profile"
)

type Dependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Database   *sql.DB
	Repository *repository.Repository
	Outbound   *outbound.Outbound
}

type Service struct {
	Account     *account.Service
	AdminChange *adminchange.Service
	Anime       *anime.Service
	Card        *card.Service
	CardTag     *cardtag.Service
	Catalog     *catalog.Service
	Challenge   *challenge.Service
	CheckIn     *checkin.Service
	CheckInPlan *checkinplan.Service
	Friend      *friend.Service
	Inbox       *inbox.Service
	McpOAuth    *mcpoauth.Service
	Mission     *mission.Service
	Monitoring  *monitoring.Service
	Pack        *pack.Service
	PackPool    *packpool.Service
	Push        *push.Service
	UserBalance *userbalance.Service
	UserCard    *usercard.Service
	UserProfile *userprofile.Service
}

func New(d Dependency) *Service {
	pushService := push.New(push.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Repository: d.Repository,
		Outbound:   d.Outbound,
	})

	challengeService := challenge.New(challenge.Dependency{
		Config:     d.Config,
		Repository: d.Repository,
	})
	userProfileService := userprofile.New(userprofile.Dependency{
		Repository: d.Repository,
		Challenge:  challengeService,
	})

	return &Service{
		Challenge: challengeService,
		Account: account.New(account.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
			Outbound:   d.Outbound,
		}),
		AdminChange: adminchange.New(adminchange.Dependency{Repository: d.Repository}),
		Anime: anime.New(anime.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
			Outbound:   d.Outbound,
		}),
		Card: card.New(card.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
			Outbound:   d.Outbound,
		}),
		CardTag: cardtag.New(cardtag.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
		}),
		Catalog: catalog.New(catalog.Dependency{
			Repository: d.Repository,
			Outbound:   d.Outbound,
		}),
		CheckIn: checkin.New(checkin.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
		}),
		CheckInPlan: checkinplan.New(checkinplan.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
		}),
		Friend: friend.New(friend.Dependency{Repository: d.Repository, UserProfile: userProfileService}),
		Inbox:  inbox.New(inbox.Dependency{Repository: d.Repository}),
		McpOAuth: mcpoauth.New(mcpoauth.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Repository: d.Repository,
		}),
		Mission:    mission.New(mission.Dependency{Repository: d.Repository}),
		Monitoring: monitoring.New(monitoring.Dependency{Repository: d.Repository}),
		Pack: pack.New(pack.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
			Outbound:   d.Outbound,
			Push:       pushService,
		}),
		PackPool: packpool.New(packpool.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
			Outbound:   d.Outbound,
			Push:       pushService,
		}),
		Push: pushService,
		UserBalance: userbalance.New(userbalance.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
		}),
		UserCard: usercard.New(usercard.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
		}),
		UserProfile: userProfileService,
	}
}

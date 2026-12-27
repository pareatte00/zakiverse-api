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
	checkin "github.com/zakiverse/zakiverse-api/src/service/check_in"
	checkinplan "github.com/zakiverse/zakiverse-api/src/service/check_in_plan"
	mcpoauth "github.com/zakiverse/zakiverse-api/src/service/mcp_oauth"
	"github.com/zakiverse/zakiverse-api/src/service/monitoring"
	"github.com/zakiverse/zakiverse-api/src/service/pack"
	packpool "github.com/zakiverse/zakiverse-api/src/service/pack_pool"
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
	CheckIn     *checkin.Service
	CheckInPlan *checkinplan.Service
	McpOAuth    *mcpoauth.Service
	Monitoring  *monitoring.Service
	Pack        *pack.Service
	PackPool    *packpool.Service
	UserBalance *userbalance.Service
	UserCard    *usercard.Service
	UserProfile *userprofile.Service
}

func New(d Dependency) *Service {
	return &Service{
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
		McpOAuth: mcpoauth.New(mcpoauth.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Repository: d.Repository,
		}),
		Monitoring: monitoring.New(monitoring.Dependency{Repository: d.Repository}),
		Pack: pack.New(pack.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
			Outbound:   d.Outbound,
		}),
		PackPool: packpool.New(packpool.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
			Outbound:   d.Outbound,
		}),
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
		UserProfile: userprofile.New(userprofile.Dependency{
			Config:     d.Config,
			Credential: d.Credential,
			Database:   d.Database,
			Repository: d.Repository,
		}),
	}
}

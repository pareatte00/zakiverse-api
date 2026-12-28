package push

import (
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/outbound"
	"github.com/zakiverse/zakiverse-api/src/repository"
)

type Dependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Repository *repository.Repository
	Outbound   *outbound.Outbound
}

type Service struct {
	config     config.ConfigConstant
	credential config.ConfigCredential
	repository *repository.Repository
	outbound   *outbound.Outbound
}

func New(d Dependency) *Service {
	return &Service{
		config:     d.Config,
		credential: d.Credential,
		repository: d.Repository,
		outbound:   d.Outbound,
	}
}

func (s *Service) isEnabled() bool {
	return s.config.Outbound.WebPush.PublicKey != "" && s.credential.WebPushPrivateKey != ""
}

// PublicKey is what a browser needs to subscribe, empty while notifications are off.
func (s *Service) PublicKey() string {
	if !s.isEnabled() {
		return ""
	}
	return s.config.Outbound.WebPush.PublicKey
}

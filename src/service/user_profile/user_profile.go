package userprofile

import (
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/src/service/challenge"
)

type Dependency struct {
	Repository *repository.Repository
	Challenge  *challenge.Service
}

type Service struct {
	repository *repository.Repository
	challenge  *challenge.Service
}

func New(d Dependency) *Service {
	return &Service{repository: d.Repository, challenge: d.Challenge}
}

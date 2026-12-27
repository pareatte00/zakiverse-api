// Package catalog looks up anime and characters outside Zakiverse and suggests
// packs from them. It saves nothing.
package catalog

import (
	"github.com/zakiverse/zakiverse-api/src/outbound"
	"github.com/zakiverse/zakiverse-api/src/repository"
)

type Dependency struct {
	Repository *repository.Repository
	Outbound   *outbound.Outbound
}

type Service struct {
	repository *repository.Repository
	outbound   *outbound.Outbound
}

func New(d Dependency) *Service {
	return &Service{
		repository: d.Repository,
		outbound:   d.Outbound,
	}
}

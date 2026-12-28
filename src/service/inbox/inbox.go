package inbox

import (
	"encoding/json"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
)

type Dependency struct {
	Repository *repository.Repository
}

type Service struct {
	repository *repository.Repository
}

func New(d Dependency) *Service {
	return &Service{repository: d.Repository}
}

func packIDsOf(message modelx.InboxMessage) []uuid.UUID {
	var ids []uuid.UUID
	_ = json.Unmarshal([]byte(message.PackIds), &ids)
	return ids
}

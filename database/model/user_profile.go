package modelx

import (
	"encoding/json"

	"github.com/google/uuid"
)

// ShowcaseCardIDs decodes the showcase_cards column, in display order.
func (p UserProfile) ShowcaseCardIDs() []uuid.UUID {
	var ids []uuid.UUID
	_ = json.Unmarshal([]byte(p.ShowcaseCards), &ids)
	return ids
}

package modelx

import (
	"encoding/json"
	"slices"

	"github.com/google/uuid"
)

// ShowcaseSpots decodes the showcase_cards column, in display order. An empty spot
// is uuid.Nil.
func (p UserProfile) ShowcaseSpots() []uuid.UUID {
	var ids []uuid.UUID
	_ = json.Unmarshal([]byte(p.ShowcaseCards), &ids)
	return ids
}

// ShowcaseCardIDs are the favorite cards without the empty spots.
func (p UserProfile) ShowcaseCardIDs() []uuid.UUID {
	return slices.DeleteFunc(p.ShowcaseSpots(), func(id uuid.UUID) bool { return id == uuid.Nil })
}

package adminchange

import (
	"reflect"
	"testing"
)

func TestDiff(t *testing.T) {
	card := func(weight float64) map[string]any { return map[string]any{"name": "Gon", "weight": weight} }

	before, after := diff(
		Snapshot{"name": "a", "image": "x", "updated_at": "1", "event": "halloween", "cards": map[string]any{"1": card(1), "2": card(1), "3": card(1)}},
		Snapshot{"name": "b", "image": "x", "updated_at": "2", "event": nil, "cards": map[string]any{"1": card(1), "2": card(5), "4": card(1)}},
	)
	wantBefore := Snapshot{"name": "a", "event": "halloween", "cards": map[string]any{"2": card(1), "3": card(1)}}
	wantAfter := Snapshot{"name": "b", "event": nil, "cards": map[string]any{"2": card(5), "4": card(1)}}
	if !reflect.DeepEqual(before, wantBefore) || !reflect.DeepEqual(after, wantAfter) {
		t.Errorf("got %v -> %v", before, after)
	}

	created := Snapshot{"name": "new", "updated_at": "1"}
	if before, after := diff(nil, created); before != nil || !reflect.DeepEqual(after, created) {
		t.Errorf("a create keeps the whole thing: %v -> %v", before, after)
	}
	if before, after := diff(created, nil); after != nil || !reflect.DeepEqual(before, created) {
		t.Errorf("a delete keeps the whole thing: %v -> %v", before, after)
	}
}

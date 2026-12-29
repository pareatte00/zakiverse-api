package main

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
)

func rowOf(t *testing.T, text string) row {
	t.Helper()
	var r row
	if err := json.Unmarshal([]byte(text), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCompareLeavesTheLiveScheduleAlone(t *testing.T) {
	pool := tables[slices.IndexFunc(tables, func(t table) bool { return t.name == "pack_pool" })]
	live := `{"id":"a","name":"Daily","is_active":true,"open_at":"1","close_at":null,"rotation_type":"daily","rotation_day":null,"rotation_interval":1,"rotation_hour":20,"next_rotation_at":"9","round_started_at":"8","updated_at":"2"}`

	for name, test := range map[string]struct {
		local string
		want  []string
	}{
		"same":           {`{"id":"a","name":"Daily","is_active":false,"open_at":"1","close_at":null,"rotation_type":"daily","rotation_day":null,"rotation_interval":1,"rotation_hour":20,"next_rotation_at":"5","round_started_at":"4","updated_at":"3"}`, nil},
		"new name":       {`{"id":"a","name":"Every day","is_active":false,"open_at":"1","close_at":null,"rotation_type":"daily","rotation_day":null,"rotation_interval":1,"rotation_hour":20,"next_rotation_at":"5"}`, []string{"name"}},
		"other hour":     {`{"id":"a","name":"Daily","is_active":false,"open_at":"1","close_at":null,"rotation_type":"daily","rotation_day":null,"rotation_interval":1,"rotation_hour":21,"next_rotation_at":"5"}`, []string{"next_rotation_at", "rotation_hour"}},
		"other open day": {`{"id":"a","name":"Daily","is_active":false,"open_at":"7","close_at":null,"rotation_type":"daily","rotation_day":null,"rotation_interval":1,"rotation_hour":20,"next_rotation_at":"5"}`, []string{"is_active", "open_at"}},
	} {
		changes, err := compare(pool, content{rows: map[string]row{"a": rowOf(t, test.local)}}, content{rows: map[string]row{"a": rowOf(t, live)}})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		if len(changes) > 0 {
			got = slices.Sorted(maps.Keys(changes[0].values))
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}

func TestCompareOnlyRemovesLinks(t *testing.T) {
	live := content{rows: map[string]row{"a": {"id": json.RawMessage(`"a"`)}}}
	for _, table := range tables {
		changes, err := compare(table, content{}, live)
		if err != nil {
			t.Fatal(err)
		}
		if isRemoved := changes[0].kind == removed; isRemoved != (table.name == "pack_card" || table.name == "combine_set_card") {
			t.Errorf("%s: %s", table.name, changes[0].kind)
		}
		if isEmpty := codeOf(changes) == ""; isEmpty == table.removes {
			t.Errorf("%s: code %q", table.name, codeOf(changes))
		}
	}
	if _, err := compare(tables[0], content{columns: []string{"id"}}, live); err == nil {
		t.Error("other columns are not an error")
	}
}

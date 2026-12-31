package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type table struct {
	name, label string
	// own are the columns each database keeps for itself.
	own []string
	// removes is for rows that only say what belongs together.
	removes bool
	// skip leaves out more columns of a row that is already live.
	skip func(local, live row) []string
}

// hasTimes tells if the table has created_at and updated_at; links have not.
func (t table) hasTimes() bool { return !t.removes }

// tables are in the order in which rows can point to each other.
var tables = []table{
	{name: "anime", label: "title"},
	{name: "card_tag", label: "name"},
	{name: "card", label: "name"},
	{name: "pack_pool", label: "name", own: []string{"last_rotated_at", "round_started_at"}, skip: skipSchedule},
	{name: "pack", label: "name", own: []string{"last_pool_activated_at", "announced_at", "first_announced_at"}},
	{name: "pack_card", removes: true},
	{name: "check_in_plan", label: "name"},
	{name: "combine_set", label: "title"},
	{name: "combine_set_card", removes: true},
}

// skipSchedule leaves alone what the live schedule moved by itself: this
// computer may have been off when a pool opened or its packs changed.
func skipSchedule(local, live row) (columns []string) {
	hasTimes := !local.isNull("open_at") || !local.isNull("close_at")
	if hasTimes && local.same(live, "open_at", "close_at") {
		columns = append(columns, "is_active")
	}
	if local.same(live, "rotation_type", "rotation_day", "rotation_interval", "rotation_hour") {
		columns = append(columns, "next_rotation_at")
	}
	return columns
}

type row map[string]json.RawMessage

func (r row) isNull(column string) bool { return string(r[column]) == "null" }

func (r row) same(other row, columns ...string) bool {
	return !slices.ContainsFunc(columns, func(c string) bool { return !bytes.Equal(r[c], other[c]) })
}

func (r row) text(column string) (s string) {
	_ = json.Unmarshal(r[column], &s)
	return s
}

type content struct {
	columns []string
	rows    map[string]row
}

type kind string

const (
	added   kind = "new"
	changed kind = "changed"
	removed kind = "removed"
	// kept is only on the live side.
	kept kind = "only live, kept"
)

type change struct {
	table  table
	kind   kind
	id     string
	label  string
	values row
}

func compare(t table, local, live content) (changes []change, err error) {
	if !slices.Equal(local.columns, live.columns) {
		return nil, fmt.Errorf("%s has other columns in the live database; push the API first", t.name)
	}

	for _, id := range slices.Sorted(maps.Keys(local.rows)) {
		row := maps.Clone(local.rows[id])
		for _, column := range t.own {
			delete(row, column)
		}
		c := change{table: t, kind: added, id: id, label: row.text(t.label), values: row}

		if old, ok := live.rows[id]; ok {
			c.kind = changed
			ignored := []string{"id", "created_at", "updated_at"}
			if t.skip != nil {
				ignored = append(ignored, t.skip(row, old)...)
			}
			for _, column := range ignored {
				delete(row, column)
			}
			maps.DeleteFunc(row, func(column string, value json.RawMessage) bool { return bytes.Equal(value, old[column]) })
			if len(row) == 0 {
				continue
			}
		}
		changes = append(changes, c)
	}

	for _, id := range slices.Sorted(maps.Keys(live.rows)) {
		if _, ok := local.rows[id]; ok {
			continue
		}
		c := change{table: t, kind: kept, id: id, label: live.rows[id].text(t.label)}
		if t.removes {
			c.kind = removed
		}
		changes = append(changes, c)
	}
	return changes, nil
}

// codeOf names a set of changes, so what is sent is what was looked at. It is
// empty when there is nothing to send.
func codeOf(changes []change) string {
	hash := sha256.New()
	isEmpty := true
	for _, c := range changes {
		if c.kind == kept {
			continue
		}
		isEmpty = false
		values, _ := json.Marshal(c.values)
		fmt.Fprintln(hash, c.table.name, c.kind, c.id, string(values))
	}
	if isEmpty {
		return ""
	}
	return fmt.Sprintf("%x", hash.Sum(nil))[:8]
}

func describe(changes []change) string {
	var out strings.Builder
	for _, t := range tables {
		for _, k := range []kind{added, changed, removed, kept} {
			var labels []string
			for _, c := range changes {
				if c.table.name != t.name || c.kind != k {
					continue
				}
				label := c.label
				if k == changed {
					label += " (" + strings.Join(slices.Sorted(maps.Keys(c.values)), ", ") + ")"
				}
				labels = append(labels, label)
			}
			if len(labels) == 0 {
				continue
			}
			fmt.Fprintf(&out, "%s: %d %s\n", t.name, len(labels), k)
			if t.label == "" {
				continue
			}
			for _, label := range labels {
				fmt.Fprintf(&out, "  %s\n", label)
			}
		}
	}
	return out.String()
}

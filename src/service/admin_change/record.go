package adminchange

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

// Snapshot is a resource's fields at one moment; nil when it does not exist.
type Snapshot map[string]any

func (s *Service) Snapshot(ctx context.Context, resource string, id uuid.UUID) (Snapshot, error) {
	data, found, err := s.repository.AdminChange.Snapshot(ctx, resource, id)
	if err != nil || !found {
		return nil, err
	}
	var snapshot Snapshot
	return snapshot, json.Unmarshal(data, &snapshot)
}

type RecordParam struct {
	AccountID  uuid.UUID
	Method     string
	Route      string
	Resource   string
	ResourceID *uuid.UUID
	Request    json.RawMessage
	Before     Snapshot
	After      Snapshot
}

func (s *Service) Record(ctx context.Context, param RecordParam) error {
	row := modelx.AdminChange{
		AccountID:    param.AccountID,
		Method:       param.Method,
		Route:        param.Route,
		Resource:     param.Resource,
		ResourceID:   param.ResourceID,
		ResourceName: nameOf(param.After, param.Before),
		Request:      "{}",
	}
	if json.Valid(param.Request) {
		row.Request = string(param.Request)
	}

	before, after := diff(param.Before, param.After)
	var err error
	if row.Before, err = encode(before); err != nil {
		return err
	}
	if row.After, err = encode(after); err != nil {
		return err
	}
	return s.repository.AdminChange.CreateOne(ctx, row)
}

// diff keeps only what differs between two snapshots, one level into nested
// objects, so changing one card of a pack does not store all of them. With one
// side missing, the other is kept whole.
func diff(before, after Snapshot) (Snapshot, Snapshot) {
	if before == nil || after == nil {
		return before, after
	}
	outBefore, outAfter := Snapshot{}, Snapshot{}
	for _, key := range keys(before, after) {
		if key == "updated_at" {
			continue
		}
		from, inBefore := before[key]
		to, inAfter := after[key]
		if reflect.DeepEqual(from, to) && inBefore == inAfter {
			continue
		}
		fromObject, ok1 := from.(map[string]any)
		toObject, ok2 := to.(map[string]any)
		if ok1 && ok2 {
			nestedBefore, nestedAfter := map[string]any{}, map[string]any{}
			for _, k := range keys(fromObject, toObject) {
				a, inA := fromObject[k]
				b, inB := toObject[k]
				if reflect.DeepEqual(a, b) && inA == inB {
					continue
				}
				if inA {
					nestedBefore[k] = a
				}
				if inB {
					nestedAfter[k] = b
				}
			}
			outBefore[key], outAfter[key] = nestedBefore, nestedAfter
			continue
		}
		if inBefore {
			outBefore[key] = from
		}
		if inAfter {
			outAfter[key] = to
		}
	}
	return outBefore, outAfter
}

func keys(maps ...map[string]any) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range maps {
		for key := range m {
			if !seen[key] {
				seen[key] = true
				out = append(out, key)
			}
		}
	}
	return out
}

func nameOf(snapshots ...Snapshot) string {
	for _, snapshot := range snapshots {
		for _, key := range []string{"name", "title"} {
			if name, ok := snapshot[key].(string); ok {
				return name
			}
		}
	}
	return ""
}

func encode(snapshot Snapshot) (*string, error) {
	if snapshot == nil {
		return nil, nil
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	text := string(data)
	return &text, nil
}

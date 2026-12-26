package binder

import "github.com/google/uuid"

// UUIDPtr converts a validated *string UUID into *uuid.UUID. Use in handlers
// where a UUID query/form field is bound as `*string` with `validate:"...uuid"`.
func UUIDPtr(s *string) *uuid.UUID {
	if s == nil {
		return nil
	}
	id := uuid.MustParse(*s)
	return &id
}

// UUIDSlice converts a validated []string of UUIDs into []uuid.UUID. Bind as
// `[]string` with `validate:"omitempty,dive,uuid"`.
func UUIDSlice(ss []string) []uuid.UUID {
	if len(ss) == 0 {
		return nil
	}
	out := make([]uuid.UUID, len(ss))
	for i, s := range ss {
		out[i] = uuid.MustParse(s)
	}
	return out
}

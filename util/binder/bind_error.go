package binder

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/zakiverse/zakiverse-api/util/validator"
)

// bindFieldErrors turns a BINDING failure into the same field-level shape a
// VALIDATION failure produces.
//
// Without this the two halves of "bad request" answered differently: a value
// that broke a rule came back with the field named, while a value of the wrong
// TYPE came back as a bare 400 whose only explanation was `debug` — which is
// dev-only, so in production the client learned nothing at all. Same status,
// same envelope, no data.
//
// Returns nil when nothing can be extracted honestly. A caller that gets nil
// still answers 400; it just has nothing to attach, which is better than
// attaching a guess.
func bindFieldErrors(err error) []validator.FieldError {
	if err == nil {
		return nil
	}

	// The common case by far: the JSON parsed, but a value is the wrong type for
	// its field. encoding/json gives the JSON field path, which is exactly what a
	// form needs to highlight an input.
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return []validator.FieldError{{
			Field:           jsonFieldPath(typeErr),
			RejectedValue:   typeErr.Value,
			Rule:            "type",
			ConstraintValue: typeErr.Type.String(),
		}}
	}

	// The body is not JSON at all. There is no field to name — the failure is the
	// document, so it is reported against the body itself rather than invented
	// against some field.
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return []validator.FieldError{{
			Field:         "body",
			RejectedValue: fmt.Sprintf("offset %d", syntaxErr.Offset),
			Rule:          "json",
		}}
	}

	// A query or path value that would not convert — ?page=abc. gin surfaces the
	// strconv error without the field name, so the value and the expected kind
	// are all there is. Still more than the client had before.
	var numErr *strconv.NumError
	if errors.As(err, &numErr) {
		return []validator.FieldError{{
			RejectedValue: numErr.Num,
			Rule:          "type",
			// numErr.Func is ParseInt / ParseFloat / ParseBool — the closest thing
			// to an expected type that gin passes through.
			ConstraintValue: numErr.Func,
		}}
	}

	var timeErr *time.ParseError
	if errors.As(err, &timeErr) {
		return []validator.FieldError{{
			RejectedValue:   timeErr.Value,
			Rule:            "datetime",
			ConstraintValue: timeErr.Layout,
		}}
	}

	return nil
}

// jsonFieldPath is the JSON name of the field that failed, or "body" when the
// decoder could not attribute it to one.
//
// encoding/json reports the path in JSON names (`items[0].amount`), not Go ones,
// which is what the client actually sent and can highlight.
func jsonFieldPath(err *json.UnmarshalTypeError) string {
	if err.Field != "" {
		return err.Field
	}
	return "body"
}

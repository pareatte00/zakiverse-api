package code

//go:generate go run github.com/zakiverse/zakiverse-api/cmd/codegen/code

import (
	"net/http"

	"github.com/zakiverse/zakiverse-api/core/locale"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type Code string

func (c Code) Err() I {
	return I{code: c}
}

type Definition struct {
	StatusCode int
	Message    map[locale.Locale]string
}

type I struct {
	code    Code
	err     error
	fields  []validator.FieldError
	context map[string]string
}

func (c I) OK() bool {
	return c.code == ""
}

func OK() I {
	return I{}
}

func (c I) WithError(err error) I {
	return I{
		code:    c.code,
		err:     trace.WrapInternalLog(err),
		fields:  c.fields,
		context: c.context,
	}
}

// Pair `Field` with jet's column.Name() for compile-safe names that track
// schema renames:
//
//	code.DbConstraintUnique.Err().WithFields(validator.FieldError{
//	    Field:         table.ChartDifficulty.Name.Name(),
//	    RejectedValue: param.Name,
//	})
func (c I) WithFields(fields ...validator.FieldError) I {
	return I{
		code:    c.code,
		err:     c.err,
		fields:  fields,
		context: c.context,
	}
}

// WithContext names the record the failure is ABOUT, when that is not a
// rejected input. Use it instead of WithFields whenever there is no request
// field to blame: fields means "you sent this and it was wrong", so a client
// that lists them as validation failures — the documented reading — would
// render an identifier as if the caller had typed it.
//
//	code.CompanionCatalogInUse.Err().WithContext(map[string]string{
//	    "companion_id":   c.ID.String(),
//	    "companion_name": c.Name,
//	})
//
// The message stays authoritative; context only lets a client say WHICH one.
func (c I) WithContext(ctx map[string]string) I {
	return I{
		code:    c.code,
		err:     c.err,
		fields:  c.fields,
		context: ctx,
	}
}

func (c I) Code() Code {
	return c.code
}

func (c I) Error() error {
	return c.err
}

func (c I) Fields() []validator.FieldError {
	return c.fields
}

func (c I) Context() map[string]string {
	return c.context
}

func (c I) ErrorText() string {
	if c.err != nil {
		return c.err.Error()
	}

	return ""
}

var registry = map[Code]Definition{}

func reg(code Code, def Definition) {
	if _, exists := registry[code]; exists {
		panic("duplicate error code: " + string(code))
	}
	if def.StatusCode == 0 {
		panic("status code is unset (0): " + string(code))
	}

	registry[code] = def
}

func GetStatusCode(code Code) (Code, int) {
	if def, ok := registry[code]; ok {
		return code, def.StatusCode
	}

	return ErrorNotImplemented, http.StatusNotImplemented
}

func GetMessage(code Code, loc locale.Locale) string {
	def, ok := registry[code]
	if !ok {
		def = registry[ErrorNotImplemented]
	}
	if msg, ok := def.Message[loc]; ok {
		return msg
	}
	if msg, ok := def.Message[locale.EN]; ok {
		return msg
	}

	return registry[ErrorNotImplemented].Message[locale.EN]
}

package validator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const errNonStructReceived = "a non struct is received"

const (
	// tagRequired          = "required"
	// tagEmail             = "email"
	// tagMin               = "min"
	// tagMax               = "max"
	// tagUUID              = "uuid"
	// tagUUID4             = "uuid4"
	// tagOneOf             = "oneof"
	// tagHttpUrl           = "http_url"
	// tagBase64            = "base64"
	// tagStartsWith        = "startswith"
	// tagEndsWith          = "endswith"
	// tagJwt               = "jwt"
	// tagDateTime          = "datetime"
	// tagAlpha             = "alpha"
	// tagIso3166Alpha2     = "iso3166_alpha2"
	// tagIso3166Alpha3     = "iso3166_alpha3"
	tagE164              = "e164"
	tagIso8601Datetime   = "iso8601datetime"
	tagIso8601NoTimezone = "iso8601notz"
	tagGoUUID            = "gouuid"
	tagGoTime            = "gotime"
	tagDate              = "date"
	tagBirthdate         = "birthdate"
	tagTime              = "time"
	tagAlphaSpace        = "alpha_space"
	tagAlphaSpaceTH      = "alpha_space_th"
	tagAlphaTH           = "alpha_th"
	tagAlphaNumTH        = "alphanum_th"
	tagPackCode          = "pack_code"
	tagUniqueField       = "uniquefield"
	tagSplitOneOf        = "splitoneof"
	tagSplitUUID         = "splituuid"
	tagAllOrNone         = "allornone"
	tagDecimal           = "decimal"
	tagUnsignedDecimal   = "udecimal"
	tagDecimalEq         = "deq"
	tagDecimalGt         = "dgt"
	tagDecimalGte        = "dgte"
	tagDecimalLt         = "dlt"
	tagDecimalLte        = "dlte"
	tagDecimalNe         = "dne"
)

type FieldError struct {
	Field           string `json:"field"`
	RejectedValue   any    `json:"rejected_value"`
	Rule            string `json:"rule,omitempty"`
	ConstraintValue string `json:"constraint_value,omitempty"`
}

var validate *validator.Validate

func init() {
	validate = validator.New()

	validate.RegisterValidation(tagE164, vxe164)
	validate.RegisterValidation(tagGoTime, vxgotime)
	validate.RegisterValidation(tagGoUUID, vxgouuid)
	validate.RegisterValidation(tagIso8601Datetime, vxiso8601datetime)
	validate.RegisterValidation(tagIso8601NoTimezone, vxiso8601notimezone)
	validate.RegisterValidation(tagDate, vxdate)
	validate.RegisterValidation(tagBirthdate, vxbirthdate)
	validate.RegisterValidation(tagTime, vxtime)
	validate.RegisterValidation(tagAlphaSpace, vxalphaspace)
	validate.RegisterValidation(tagAlphaSpaceTH, vxalphaspaceth)
	validate.RegisterValidation(tagAlphaTH, vxalphath)
	validate.RegisterValidation(tagAlphaNumTH, vxalphanumth)
	validate.RegisterValidation(tagPackCode, vxpackcode)
	validate.RegisterValidation(tagUniqueField, vxuniquefield)
	validate.RegisterValidation(tagSplitOneOf, vxsplitoneof)
	validate.RegisterValidation(tagSplitUUID, vxsplituuid)
	validate.RegisterValidation(tagAllOrNone, vxallornone)
	validate.RegisterValidation(tagDecimal, vxdecimal)
	validate.RegisterValidation(tagUnsignedDecimal, vxudecimal)
	validate.RegisterValidation(tagDecimalEq, vxdeq)
	validate.RegisterValidation(tagDecimalGt, vxdgt)
	validate.RegisterValidation(tagDecimalGte, vxdgte)
	validate.RegisterValidation(tagDecimalLt, vxdlt)
	validate.RegisterValidation(tagDecimalLte, vxdlte)
	validate.RegisterValidation(tagDecimalNe, vxdne)
}

var extractIndexRegex = regexp.MustCompile(`\[(\d+)\]$`)

func extractIndex(s string) (string, string) {
	match := extractIndexRegex.FindStringSubmatch(s)

	if len(match) > 0 {
		return s[:len(s)-len(match[0])], match[0]
	}
	return s, ""
}

var defaultTags = []string{"json", "form", "uri", "header", "mapstructure"}

func findField(t reflect.Type, name string) (reflect.StructField, bool) {
	for f := range t.Fields() {
		f := f

		if f.Name == name {
			return f, true
		}

		if f.Anonymous {
			ft := f.Type
			for ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}

			if ft.Kind() == reflect.Struct {
				if sf, ok := findField(ft, name); ok {
					return sf, true
				}
			}
		}
	}
	return reflect.StructField{}, false
}

// structField dereferences t to a struct type and locates name on it,
// including fields promoted through embedded structs.
func structField(t reflect.Type, name string) (reflect.StructField, bool) {
	if t == nil {
		return reflect.StructField{}, false
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return reflect.StructField{}, false
	}
	return findField(t, name)
}

func getFieldName(t reflect.Type, fieldName string, tags []string) string {
	field, ok := structField(t, fieldName)
	if !ok {
		return fieldName
	}
	for _, tag := range tags {
		if v := field.Tag.Get(tag); v != "" {
			return v
		}
	}
	return fieldName
}

// getInnerType resolves the struct type behind fieldName, unwrapping pointers
// and slice/array elements. Navigation stays at the type level on purpose:
// reflect values reached through unexported embedded fields are read-only and
// panic on Interface(), but types carry no such restriction.
func getInnerType(t reflect.Type, fieldName string) reflect.Type {
	field, ok := structField(t, fieldName)
	if !ok {
		return nil
	}

	ft := field.Type
	for ft.Kind() == reflect.Pointer {
		ft = ft.Elem()
	}
	if ft.Kind() == reflect.Slice || ft.Kind() == reflect.Array {
		ft = ft.Elem()
		for ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
	}

	if ft.Kind() == reflect.Struct {
		return ft
	}
	return nil
}

// safeValue guards FieldError.Value(), which panics for values the validator
// captured through unexported embedded fields.
func safeValue(ferr validator.FieldError) (v any) {
	defer func() {
		if recover() != nil {
			v = nil
		}
	}()
	return ferr.Value()
}

func Validate(vs any) (isValid bool, fieldErrors []FieldError, validatorError error) {
	defer func() {
		if r := recover(); r != nil {
			validatorError = fmt.Errorf("validator panic: %v", r)
		}
	}()

	if vs == nil {
		return false, nil, errors.New("validation input is nil")
	}

	t := reflect.TypeOf(vs)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return false, nil, errors.New("validation expects a struct")
	}

	verrors := validate.Struct(vs)
	if verrors == nil {
		return true, nil, nil
	}

	validationErrors, ok := verrors.(validator.ValidationErrors)
	if !ok {
		return false, nil, verrors
	}

	for _, ferr := range validationErrors {
		errorType := t

		structInfo := strings.Split(ferr.StructNamespace(), ".")
		if len(structInfo) <= 1 {
			return false, nil, errors.New(errNonStructReceived)
		}

		var errFieldName string
		var prevOriginalFieldName string

		for fieldIndex, originalFieldName := range structInfo {
			if fieldIndex == 0 {
				continue
			}
			if fieldIndex >= 2 {
				errorType = getInnerType(errorType, prevOriginalFieldName)
			}

			fieldNamePattern, indexPattern := extractIndex(originalFieldName)
			prevOriginalFieldName = fieldNamePattern

			// Embedded structs are flattened on the wire — skip their segment.
			if field, ok := structField(errorType, fieldNamePattern); ok && field.Anonymous {
				continue
			}

			innerErrFieldName := getFieldName(errorType, fieldNamePattern, defaultTags) + indexPattern
			if errFieldName != "" {
				innerErrFieldName = "." + innerErrFieldName
			}
			errFieldName += innerErrFieldName
		}

		fieldErrors = append(fieldErrors, FieldError{
			Field:           errFieldName,
			RejectedValue:   safeValue(ferr),
			Rule:            ferr.Tag(),
			ConstraintValue: ferr.Param(),
		})
	}

	return false, fieldErrors, nil
}

// ValidateSent checks the top-level fields a partial update sent, by JSON key.
// Validate cannot: `omitempty` skips a zero value, so {"interval": 0} passes
// min=1, and null turns into a zero value.
func ValidateSent(vs any, sent map[string]any) []FieldError {
	v := reflect.Indirect(reflect.ValueOf(vs))
	if v.Kind() != reflect.Struct {
		return nil
	}

	var fieldErrors []FieldError
	for i := range v.NumField() {
		field := v.Type().Field(i)
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		raw, ok := sent[key]
		if !ok || !field.IsExported() || field.Type.Kind() == reflect.Pointer {
			continue
		}
		if raw == nil {
			fieldErrors = append(fieldErrors, FieldError{Field: key, Rule: "required"})
			continue
		}
		rules, optional := strings.CutPrefix(field.Tag.Get("validate"), "omitempty,")
		if !optional || !v.Field(i).IsZero() {
			continue
		}
		var failed validator.ValidationErrors
		if errors.As(validate.Var(v.Field(i).Interface(), rules), &failed) {
			fieldErrors = append(fieldErrors, FieldError{
				Field:           key,
				RejectedValue:   raw,
				Rule:            failed[0].Tag(),
				ConstraintValue: failed[0].Param(),
			})
		}
	}
	return fieldErrors
}

var vxiso8601datetimeregexstr = "^(?:[1-9]\\d{3}-(?:(?:0[1-9]|1[0-2])-(?:0[1-9]|1\\d|2[0-8])|(?:0[13-9]|1[0-2])-(?:29|30)|(?:0[13578]|1[02])-31)|(?:[1-9]\\d(?:0[48]|[2468][048]|[13579][26])|(?:[2468][048]|[13579][26])00)-02-29)T(?:[01]\\d|2[0-3]):[0-5]\\d:[0-5]\\d(?:\\.\\d{1,9})?(?:Z|[+-][01]\\d:[0-5]\\d)$"
var vxiso8601datetimeregex = regexp.MustCompile(vxiso8601datetimeregexstr)

func vxiso8601datetime(fl validator.FieldLevel) bool {
	return vxiso8601datetimeregex.MatchString(fl.Field().String())
}

var vxiso8601notimezoneregexstr = "^(?:[1-9]\\d{3}-(?:(?:0[1-9]|1[0-2])-(?:0[1-9]|1\\d|2[0-8])|(?:0[13-9]|1[0-2])-(?:29|30)|(?:0[13578]|1[02])-31)|(?:[1-9]\\d(?:0[48]|[2468][048]|[13579][26])|(?:[2468][048]|[13579][26])00)-02-29)T(?:[01]\\d|2[0-3]):[0-5]\\d:[0-5]\\d(?:\\.\\d{1,9})?$"
var vxiso8601notimezoneregex = regexp.MustCompile(vxiso8601notimezoneregexstr)

func vxiso8601notimezone(fl validator.FieldLevel) bool {
	return vxiso8601notimezoneregex.MatchString(fl.Field().String())
}

func vxgotime(fl validator.FieldLevel) bool {
	field := fl.Field()

	if field.Kind() == reflect.Pointer {
		if field.IsNil() {
			return true
		}
		field = field.Elem()
	}

	t, ok := field.Interface().(time.Time)
	if !ok {
		return false
	}

	return !t.IsZero()
}

func vxgouuid(fl validator.FieldLevel) bool {
	field := fl.Field()

	if field.Kind() == reflect.Pointer {
		if field.IsNil() {
			return true
		}
		field = field.Elem()
	}

	t, ok := field.Interface().(uuid.UUID)
	if !ok {
		return false
	}

	return t != uuid.Nil
}

var vxdateregexstr = "^(?:[1-9]\\d{3}-(?:(?:0[1-9]|1[0-2])-(?:0[1-9]|1\\d|2[0-8])|(?:0[13-9]|1[0-2])-(?:29|30)|(?:0[13578]|1[02])-31)|(?:[1-9]\\d(?:0[48]|[2468][048]|[13579][26])|(?:[2468][048]|[13579][26])00)-02-29)$"
var vxdateregex = regexp.MustCompile(vxdateregexstr)

func vxdate(fl validator.FieldLevel) bool {
	return vxdateregex.MatchString(fl.Field().String())
}

var vxyearregex = regexp.MustCompile(`^[1-9]\d{3}$`)

// vxbirthdate accepts a full date or a year alone.
func vxbirthdate(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	return vxdateregex.MatchString(s) || vxyearregex.MatchString(s)
}

var vxtimeregexstr = `^(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d{1,9})?$`
var vxtimeregex = regexp.MustCompile(vxtimeregexstr)

func vxtime(fl validator.FieldLevel) bool {
	return vxtimeregex.MatchString(fl.Field().String())
}

var vxalphaspaceregexstr = `^[a-zA-Z\s]+$`
var vxalphaspaceregex = regexp.MustCompile(vxalphaspaceregexstr)

func vxalphaspace(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	if len(s) == 0 {
		return false
	}
	if s[0] == ' ' || s[len(s)-1] == ' ' {
		return false
	}

	return vxalphaspaceregex.MatchString(fl.Field().String())
}

var vxalphaspacethregexstr = `^[a-zA-Zก-๏\s]+$`
var vxalphaspacethregex = regexp.MustCompile(vxalphaspacethregexstr)

func vxalphaspaceth(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	if len(s) == 0 {
		return false
	}
	if s[0] == ' ' || s[len(s)-1] == ' ' {
		return false
	}

	return vxalphaspacethregex.MatchString(fl.Field().String())
}

var vxalphathregexstr = `^[a-zA-Zก-๏]+$`
var vxalphathregex = regexp.MustCompile(vxalphathregexstr)

// Ref regex https://www.ninenik.com/%E0%B9%81%E0%B8%99%E0%B8%A7%E0%B8%97%E0%B8%B2%E0%B8%87%E0%B8%95%E0%B8%A3%E0%B8%A7%E0%B8%88%E0%B8%82%E0%B9%89%E0%B8%AD%E0%B8%A1%E0%B8%B9%E0%B8%A5%E0%B9%80%E0%B8%89%E0%B8%9E%E0%B8%B2%E0%B8%B0%E0%B8%A0%E0%B8%B2%E0%B8%A9%E0%B8%B2%E0%B9%84%E0%B8%97%E0%B8%A2_%E0%B8%A0%E0%B8%B2%E0%B8%A9%E0%B8%B2%E0%B8%AD%E0%B8%B1%E0%B8%87%E0%B8%81%E0%B8%A4%E0%B8%A9%E0%B8%94%E0%B9%89%E0%B8%A7%E0%B8%A2_Regular_Expression-877.html
func vxalphath(fl validator.FieldLevel) bool {
	return vxalphathregex.MatchString(fl.Field().String())
}

// Latin letters, digits and Thai — and deliberately nothing else. No space, no
// underscore, no punctuation, and no zero-width or combining characters from
// outside the Thai block, which is what stops invisible-character evasion of the
// username word filter before it starts.
var vxalphanumthregexstr = `^[a-zA-Z0-9ก-๏]+$`
var vxalphanumthregex = regexp.MustCompile(vxalphanumthregexstr)

func vxalphanumth(fl validator.FieldLevel) bool {
	return vxalphanumthregex.MatchString(fl.Field().String())
}

var packCodeRegex = regexp.MustCompile(`^[A-Z]{2}-[0-9]{2}$`)

// vxpackcode takes the ID printed on a pack: two letters, a dash and two numbers, like HH-01.
func vxpackcode(fl validator.FieldLevel) bool {
	return packCodeRegex.MatchString(fl.Field().String())
}

func vxuniquefield(fl validator.FieldLevel) bool {
	slice := fl.Field()

	if slice.Kind() != reflect.Slice && slice.Kind() != reflect.Array {
		return true
	}

	if slice.Len() == 0 {
		return true
	}

	elemType := slice.Index(0).Kind()
	if elemType != reflect.Struct {
		return false
	}

	params := strings.Split(fl.Param(), " ")
	seen := make(map[string]bool)

	for _, param := range params {
		for i := 0; i < slice.Len(); i++ {
			item := slice.Index(i)
			field := item.FieldByName(param)

			if !field.IsValid() {
				return false
			}

			value := field.String()
			if seen[value] {
				return false
			}
			seen[value] = true
		}
	}

	return true
}

func vxsplitoneof(fl validator.FieldLevel) bool {
	f := fl.Field()
	v, ok := f.Interface().(string)
	if !ok {
		return false
	}

	optionStr := fl.Param()
	options := strings.Split(optionStr, " ")
	v2 := strings.SplitSeq(v, ",")

	for v3 := range v2 {
		if slices.Contains(options, v3) {
			return true
		}
	}

	return false
}

func vxallornone(fl validator.FieldLevel) bool {
	p := fl.Parent()

	optionStr := fl.Param()
	options := strings.Split(optionStr, " ")

	var fieldSet []bool

	for _, option := range options {
		f := p.FieldByName(option)
		if !f.IsValid() {
			return false
		}

		if !isemptyvalue(f.Interface()) {
			fieldSet = append(fieldSet, true)
		} else {
			fieldSet = append(fieldSet, false)
		}

	}

	allSet := true
	noneSet := true
	for _, set := range fieldSet {
		if !set {
			allSet = false
		}
		if set {
			noneSet = false
		}
	}

	return allSet || noneSet
}

func isemptyvalue(value any) bool {
	v := reflect.ValueOf(value)

	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Slice, reflect.Array:
		return v.Len() == 0
	case reflect.Map:
		return v.Len() == 0
	case reflect.Pointer:
		return v.IsNil()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	default:
		return false
	}
}

func vxsplituuid(fl validator.FieldLevel) bool {
	f := fl.Field()
	v, ok := f.Interface().(string)
	if !ok {
		return false
	}

	v2 := strings.SplitSeq(v, ",")

	for v3 := range v2 {
		if _, ok := uuid.Parse(v3); ok != nil {
			return false
		}
	}

	return true
}

var vxe164regexstr = `^\+[1-9]\d{1,14}$`
var vxe164regex = regexp.MustCompile(vxe164regexstr)

var vxe164localregexstr = `^0\d{9}$`
var vxe164localregex = regexp.MustCompile(vxe164localregexstr)

func vxe164(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	if vxe164regex.MatchString(phone) {
		return true
	}
	return vxe164localregex.MatchString(phone)
}

var vxdecimalregexstr = `^-?\d+(\.\d{1,2})?$`
var vxdecimalregex = regexp.MustCompile(vxdecimalregexstr)

func vxdecimal(fl validator.FieldLevel) bool {
	f := fl.Field()

	if v, ok := f.Interface().(decimal.Decimal); ok {
		s := v.String()
		return vxdecimalregex.MatchString(s)
	}

	return false
}

var vxudecimalregexstr = `^-?\d+(\.\d*)?$`
var vxudecimalregex = regexp.MustCompile(vxudecimalregexstr)

func vxudecimal(fl validator.FieldLevel) bool {
	f := fl.Field()

	if v, ok := f.Interface().(decimal.Decimal); ok {
		return vxudecimalregex.MatchString(v.String())
	}

	return false
}

func vxdeq(fl validator.FieldLevel) bool {
	f := fl.Field()
	fparams := fl.Param()

	v2, err := decimal.NewFromString(fparams)
	if err != nil {
		return false
	}

	if v, ok := f.Interface().(decimal.Decimal); ok {
		return v.Equal(v2)
	}

	return false
}

func vxdgt(fl validator.FieldLevel) bool {
	f := fl.Field()
	fparams := fl.Param()

	v2, err := decimal.NewFromString(fparams)
	if err != nil {
		return false
	}

	if v, ok := f.Interface().(decimal.Decimal); ok {
		return v.GreaterThan(v2)
	}

	return false
}

func vxdgte(fl validator.FieldLevel) bool {
	f := fl.Field()
	fparams := fl.Param()

	v2, err := decimal.NewFromString(fparams)
	if err != nil {
		return false
	}

	if v, ok := f.Interface().(decimal.Decimal); ok {
		return v.GreaterThanOrEqual(v2)
	}

	return false
}

func vxdlt(fl validator.FieldLevel) bool {
	f := fl.Field()
	fparams := fl.Param()

	v2, err := decimal.NewFromString(fparams)
	if err != nil {
		return false
	}

	if v, ok := f.Interface().(decimal.Decimal); ok {
		return v.LessThan(v2)
	}

	return false
}

func vxdlte(fl validator.FieldLevel) bool {
	f := fl.Field()
	fparams := fl.Param()

	v2, err := decimal.NewFromString(fparams)
	if err != nil {
		return false
	}

	if v, ok := f.Interface().(decimal.Decimal); ok {
		return v.LessThanOrEqual(v2)
	}

	return false
}

func vxdne(fl validator.FieldLevel) bool {
	f := fl.Field()
	fparams := fl.Param()

	v2, err := decimal.NewFromString(fparams)
	if err != nil {
		return false
	}

	if v, ok := f.Interface().(decimal.Decimal); ok {
		return !v.Equal(v2)
	}

	return false
}

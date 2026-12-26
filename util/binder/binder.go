package binder

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/zakiverse/zakiverse-api/core/code"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/response"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

// FormOpt: absent → Undefined, present → Defined(v). Two-state (forms
// can't express null). Use for non-string fields; for *string prefer
// FormOptString.
func FormOpt[T any](c *gin.Context, key string, v T) opt.Optional[T] {
	if _, ok := formValue(c, key); ok {
		return opt.Defined(v)
	}
	return opt.Undefined[T]()
}

// FormOptString: absent → Undefined, present-empty → Defined(nil) (clear
// to NULL), present-with-value → Defined(&v). Reads directly from the
// request so the validator's empty-*string quirk doesn't apply.
func FormOptString(c *gin.Context, key string) opt.Optional[*string] {
	v, ok := formValue(c, key)
	if !ok {
		return opt.Undefined[*string]()
	}
	if v == "" {
		return opt.Defined[*string](nil)
	}
	return opt.Defined(&v)
}

// formValue reads from PostForm or MultipartForm.Value, returning ok=false
// when the key is absent in both.
func formValue(c *gin.Context, key string) (string, bool) {
	if c.Request.PostForm.Has(key) {
		return c.Request.PostForm.Get(key), true
	}
	if c.Request.MultipartForm != nil {
		if vals, ok := c.Request.MultipartForm.Value[key]; ok && len(vals) > 0 {
			return vals[0], true
		}
	}
	return "", false
}

// JsonOpt: absent → Undefined, present (including null) → Defined(v).
// Requires the body to have been read via ShouldBindBufferedJson so it can
// be re-parsed. Use T=*X to distinguish explicit null from value.
func JsonOpt[T any](c *gin.Context, key string, v T) opt.Optional[T] {
	if _, ok := getOrParseJsonMap(c)[key]; ok {
		return opt.Defined(v)
	}
	return opt.Undefined[T]()
}

// JsonArrayOpt requires ShouldBindBufferedJson and preserves absent versus present, including null, in an array item.
func JsonArrayOpt[T any](c *gin.Context, arrayKey string, index int, key string, v T) opt.Optional[T] {
	items, ok := getOrParseJsonMap(c)[arrayKey].([]any)
	if !ok || index < 0 || index >= len(items) {
		return opt.Undefined[T]()
	}
	item, ok := items[index].(map[string]any)
	if !ok {
		return opt.Undefined[T]()
	}
	if _, ok := item[key]; ok {
		return opt.Defined(v)
	}
	return opt.Undefined[T]()
}

const ctxKeyJsonMap = "__binder_json_map__"

func getOrParseJsonMap(c *gin.Context) map[string]any {
	if cached, ok := c.Get(ctxKeyJsonMap); ok {
		if m, ok := cached.(map[string]any); ok {
			return m
		}
	}
	var m map[string]any
	_ = c.ShouldBindBodyWith(&m, binding.JSON)
	if m == nil {
		m = map[string]any{}
	}
	c.Set(ctxKeyJsonMap, m)
	return m
}

func validate(c *gin.Context, obj any, httpStatus int) bool {
	isValidatePass, errorFieldList, validatorErr := validator.Validate(obj)
	if validatorErr != nil {
		response.Error(c, code.HttpInternalServerError, response.NewError().WithDebug(validatorErr))
		return false
	}
	if !isValidatePass {
		if httpStatus == http.StatusUnauthorized {
			response.Error(c, code.HttpUnauthorized, nil)
		} else {
			response.Error(c, code.HttpBadRequest, response.NewError().WithFields(errorFieldList))
		}
		return false
	}

	return true
}

func BindHeader(c *gin.Context, obj any) bool {
	if err := c.ShouldBindHeader(obj); err != nil {
		response.Error(c, code.HttpUnauthorized, response.NewError().WithDebug(err))
		return false
	}

	return true
}

func ShouldBindHeader(c *gin.Context, obj any) bool {
	if !BindHeader(c, obj) {
		return false
	}
	if !validate(c, obj, http.StatusUnauthorized) {
		return false
	}

	return true
}

func BindBufferedJson(c *gin.Context, obj any) bool {
	if err := c.ShouldBindBodyWith(obj, binding.JSON); err != nil {
		response.Error(c, code.HttpBadRequest, response.NewError().
			WithFields(bindFieldErrors(err)).
			WithDebug(err))
		return false
	}

	return true
}

// ShouldBindBufferedJson is for partial updates, read with JsonOpt. An absent
// field is skipped, but one that was sent must pass its rules even when it is
// zero, and only a pointer field may be null.
func ShouldBindBufferedJson(c *gin.Context, obj any) bool {
	if !BindBufferedJson(c, obj) {
		return false
	}
	if !validate(c, obj, http.StatusBadRequest) {
		return false
	}
	if fields := validator.ValidateSent(obj, getOrParseJsonMap(c)); len(fields) > 0 {
		response.Error(c, code.HttpBadRequest, response.NewError().WithFields(fields))
		return false
	}

	return true
}

func BindJson(c *gin.Context, obj any) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		response.Error(c, code.HttpBadRequest, response.NewError().
			WithFields(bindFieldErrors(err)).
			WithDebug(err))
		return false
	}

	return true
}

func ShouldBindJson(c *gin.Context, obj any) bool {
	if !BindJson(c, obj) {
		return false
	}
	if !validate(c, obj, http.StatusBadRequest) {
		return false
	}

	return true
}

// ShouldBindOptionalJson binds a JSON body when the request carries one and
// leaves obj at its zero value when it does not.
//
// For a route that historically took no body and is gaining optional fields:
// ShouldBindJson treats an absent body as a malformed one and answers 400, which
// would reject every existing caller. Validation still runs on the zero value,
// so the fields have to be optional for that to pass.
func ShouldBindOptionalJson(c *gin.Context, obj any) bool {
	if c.Request == nil || c.Request.Body == nil || c.Request.ContentLength == 0 {
		return validate(c, obj, http.StatusBadRequest)
	}

	return ShouldBindBufferedJson(c, obj)
}

func BindUri(c *gin.Context, obj any) bool {
	if err := c.ShouldBindUri(obj); err != nil {
		response.Error(c, code.HttpBadRequest, response.NewError().
			WithFields(bindFieldErrors(err)).
			WithDebug(err))
		return false
	}

	return true
}

func ShouldBindUri(c *gin.Context, obj any) bool {
	if !BindUri(c, obj) {
		return false
	}
	if !validate(c, obj, http.StatusBadRequest) {
		return false
	}

	return true
}

func BindQuery(c *gin.Context, obj any) bool {
	if err := c.ShouldBindQuery(obj); err != nil {
		response.Error(c, code.HttpBadRequest, response.NewError().
			WithFields(bindFieldErrors(err)).
			WithDebug(err))
		return false
	}

	return true
}

func ShouldBindQuery(c *gin.Context, obj any) bool {
	if !BindQuery(c, obj) {
		return false
	}
	if !validate(c, obj, http.StatusBadRequest) {
		return false
	}

	return true
}

func BindForm(c *gin.Context, obj any) bool {
	if err := c.ShouldBind(obj); err != nil {
		response.Error(c, code.HttpBadRequest, response.NewError().
			WithFields(bindFieldErrors(err)).
			WithDebug(err))
		return false
	}

	return true
}

func ShouldBindForm(c *gin.Context, obj any) bool {
	if !BindForm(c, obj) {
		return false
	}
	if !validate(c, obj, http.StatusBadRequest) {
		return false
	}

	return true
}

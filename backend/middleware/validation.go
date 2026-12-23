package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	validatorpkg "github.com/go-playground/validator/v10"
	"github.com/parkerwinner/kor-AssetForge/apperrors"
	"github.com/parkerwinner/kor-AssetForge/validators"
)

// ValidatedRequestKey is the gin context key under which ValidateJSON
// stores the validated request value (*T).
const ValidatedRequestKey = "validated_request"

var (
	requestValidator     *validatorpkg.Validate
	requestValidatorOnce sync.Once
	requestValidatorErr  error
	bindingValidatorOnce sync.Once
)

// newRequestValidator builds the middleware's own validator instance so
// typed validation does not depend on validator.Init() having run against
// gin's binding engine first. It reads the same "binding" tags handlers
// use and reports JSON field names in errors.
func newRequestValidator() (*validatorpkg.Validate, error) {
	requestValidatorOnce.Do(func() {
		v := validatorpkg.New()
		v.SetTagName("binding")
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
		requestValidatorErr = validators.Register(v)
		requestValidator = v
	})
	return requestValidator, requestValidatorErr
}

// ensureBindingValidator registers the custom tags on gin's binding
// engine too, so a handler re-binding the restored body with
// ShouldBindJSON cannot panic on an unregistered stellar_address /
// asset_code tag if validator.Init() has not run yet. Duplicate
// registration errors are expected when Init() already ran and ignored.
func ensureBindingValidator() {
	bindingValidatorOnce.Do(func() {
		if engine, ok := binding.Validator.Engine().(*validatorpkg.Validate); ok {
			_ = validators.Register(engine)
		}
	})
}

func isStateChanging(method string) bool {
	return method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch
}

// readAndRestoreBody reads the whole body and puts it back so downstream
// handlers can bind it again exactly as before.
func readAndRestoreBody(c *gin.Context) ([]byte, error) {
	if c.Request.Body == nil {
		return nil, nil
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, err
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	c.Request.ContentLength = int64(len(body))
	return body, nil
}

// ValidateRequestBody is the global guard for state-changing requests: a
// JSON body that is present must be syntactically valid JSON and a JSON
// object or array. Malformed bodies and scalars/null (which unmarshal
// into zero structs and previously surfaced as downstream 500s) are
// rejected with 400 and per-field details before any handler runs.
//
// Empty bodies pass: some action endpoints legitimately take none, and
// routes that require a body enforce it with ValidateJSON. Non-JSON
// content types pass: RequireJSON already rejects them where required.
func ValidateRequestBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !isStateChanging(c.Request.Method) {
			c.Next()
			return
		}
		if !strings.HasPrefix(strings.ToLower(c.GetHeader("Content-Type")), "application/json") {
			c.Next()
			return
		}
		body, err := readAndRestoreBody(c)
		if err != nil {
			apperrors.AbortWithValidationError(c, errors.New("failed to read request body"))
			return
		}
		trimmed := bytes.TrimSpace(body)
		if len(trimmed) == 0 {
			c.Next()
			return
		}
		if !json.Valid(trimmed) {
			// Re-decode to surface the syntax error (with offset) instead
			// of a bare "invalid" message.
			var raw json.RawMessage
			if decodeErr := json.Unmarshal(trimmed, &raw); decodeErr != nil {
				apperrors.AbortWithValidationError(c, decodeErr)
				return
			}
			apperrors.AbortWithValidationError(c, errors.New("request body is not valid JSON"))
			return
		}
		if trimmed[0] != '{' && trimmed[0] != '[' {
			apperrors.AbortWithValidationError(c, errors.New("request body must be a JSON object"))
			return
		}
		c.Next()
	}
}

// ValidateJSON binds the request body to T and validates it against T's
// binding tags (required, email, stellar_address, asset_code, ...) before
// the handler runs. Invalid bodies return 400 with per-field details; the
// body is restored so the handler can bind it again unchanged, and the
// validated value is available via ValidatedRequest[T].
func ValidateJSON[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
		body, err := readAndRestoreBody(c)
		if err != nil {
			apperrors.AbortWithValidationError(c, errors.New("failed to read request body"))
			return
		}
		if len(bytes.TrimSpace(body)) == 0 {
			apperrors.AbortWithValidationError(c, errors.New("request body is required"))
			return
		}
		var req T
		if err := json.Unmarshal(body, &req); err != nil {
			apperrors.AbortWithValidationError(c, err)
			return
		}
		v, err := newRequestValidator()
		if err != nil {
			apperrors.AbortWithValidationError(c, err)
			return
		}
		if err := v.Struct(req); err != nil {
			apperrors.AbortWithValidationError(c, err)
			return
		}
		ensureBindingValidator()
		c.Set(ValidatedRequestKey, &req)
		c.Next()
	}
}

// ValidatedRequest returns the value stored by ValidateJSON[T], if any.
func ValidatedRequest[T any](c *gin.Context) (*T, bool) {
	value, exists := c.Get(ValidatedRequestKey)
	if !exists {
		return nil, false
	}
	req, ok := value.(*T)
	return req, ok
}

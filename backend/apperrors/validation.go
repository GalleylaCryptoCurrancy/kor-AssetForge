package apperrors

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	validatorpkg "github.com/go-playground/validator/v10"
)

// FieldValidationError describes one invalid request field.
type FieldValidationError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

// ValidationErrorResponse is the 400 body returned for invalid request
// bodies, so clients can map errors back to fields instead of receiving a
// generic 500 from a downstream handler or database call.
type ValidationErrorResponse struct {
	Error   string                 `json:"error"`
	Message string                 `json:"message"`
	Code    ErrorCode              `json:"code"`
	Details []FieldValidationError `json:"details"`
}

// FormatValidationErrors converts a binding/validation failure into
// per-field details. It understands go-playground ValidationErrors and the
// encoding/json type/syntax errors produced by malformed bodies; any other
// error becomes a single body-level detail.
func FormatValidationErrors(err error) []FieldValidationError {
	if err == nil {
		return nil
	}

	var validationErrs validatorpkg.ValidationErrors
	if errors.As(err, &validationErrs) {
		details := make([]FieldValidationError, 0, len(validationErrs))
		for _, fe := range validationErrs {
			details = append(details, FieldValidationError{
				Field:   fe.Field(),
				Tag:     fe.Tag(),
				Message: validationMessage(fe),
			})
		}
		return details
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		field := typeErr.Field
		if field == "" {
			field = "body"
		}
		return []FieldValidationError{{
			Field:   field,
			Tag:     "type",
			Message: fmt.Sprintf("%s must be of type %s", field, typeErr.Type),
		}}
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return []FieldValidationError{{
			Field:   "body",
			Tag:     "json",
			Message: fmt.Sprintf("request body is not valid JSON (offset %d)", syntaxErr.Offset),
		}}
	}

	return []FieldValidationError{{
		Field:   "body",
		Tag:     "invalid",
		Message: err.Error(),
	}}
}

func validationMessage(fe validatorpkg.FieldError) string {
	field := fe.Field()
	switch fe.Tag() {
	case "required":
		return field + " is required"
	case "email":
		return field + " must be a valid email address"
	case "url":
		return field + " must be a valid URL"
	case "stellar_address":
		return field + " must be a valid Stellar address"
	case "asset_code":
		return field + " must be a valid Stellar asset code (1-12 alphanumeric characters)"
	case "min":
		return fmt.Sprintf("%s must be at least %s", field, fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s", field, fe.Param())
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters", field, fe.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, fe.Param())
	case "gte":
		return fmt.Sprintf("%s must be at least %s", field, fe.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, fe.Param())
	default:
		return fmt.Sprintf("%s failed %s validation", field, fe.Tag())
	}
}

// AbortWithValidationError writes a 400 with per-field details and aborts
// the handler chain.
func AbortWithValidationError(c *gin.Context, err error) {
	c.AbortWithStatusJSON(http.StatusBadRequest, ValidationErrorResponse{
		Error:   http.StatusText(http.StatusBadRequest),
		Message: "request validation failed",
		Code:    CodeValidationFailed,
		Details: FormatValidationErrors(err),
	})
}

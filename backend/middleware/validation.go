package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/parkerwinner/kor-AssetForge/apperrors"
	"github.com/parkerwinner/kor-AssetForge/validator"
)

const ValidatedBodyKey = "validated_body"

// ValidateBody binds JSON into a new instance of T, validates it using go-playground/validator,
// sanitizes string fields, and aborts with 400 Bad Request if validation fails.
func ValidateBody[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload T
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, apperrors.NewValidationErrorResponse(err))
			return
		}

		validator.SanitizeStruct(&payload)
		if err := validator.ValidateStruct(&payload); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, apperrors.NewValidationErrorResponse(err))
			return
		}

		c.Set(ValidatedBodyKey, payload)
		c.Next()
	}
}

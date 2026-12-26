package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type testPayload struct {
	Email   string `json:"email" binding:"required,email"`
	Address string `json:"address" binding:"required,stellar_address"`
}

func TestValidateBody_InvalidRequestsReturn400(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/test", ValidateBody[testPayload](), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Missing required fields
	req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Invalid JSON syntax
	reqBad := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(`{invalid`))
	reqBad.Header.Set("Content-Type", "application/json")
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, reqBad)
	assert.Equal(t, http.StatusBadRequest, wBad.Code)
}

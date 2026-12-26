package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestSanitizedRequestLogger_RedactsSecretsAndPII(t *testing.T) {
	gin.SetMode(gin.TestMode)

	core, logs := observer.New(zap.InfoLevel)
	testLogger := zap.New(core)

	r := gin.New()
	r.Use(SanitizedRequestLogger(testLogger))
	r.POST("/api/v1/login", func(c *gin.Context) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid credentials",
			"token": "should-be-redacted",
		})
	})

	body := bytes.NewBufferString(`{"email":"user@example.com","password":"supersecretpassword"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/login?token=secret-query-token", body)
	req.Header.Set("Authorization", "Bearer my.jwt.token")
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Equal(t, 1, logs.Len())

	entry := logs.All()[0]
	ctxMap := entry.ContextMap()

	assert.NotContains(t, ctxMap["request_body"], "supersecretpassword")
	assert.NotContains(t, ctxMap["request_body"], "user@example.com")
	assert.Contains(t, ctxMap["request_body"], "u***@example.com")
	assert.Contains(t, ctxMap["request_body"], "[REDACTED]")

	assert.NotContains(t, ctxMap["response_body"], "should-be-redacted")
	assert.Contains(t, ctxMap["response_body"], "[REDACTED]")
}

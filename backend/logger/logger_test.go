package logger

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

func TestMaskEmail(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"standard", "elena@domain.com", "e***@domain.com"},
		{"single char local", "a@b.io", "a***@b.io"},
		{"whitespace trimmed", "  alice@example.org  ", "a***@example.org"},
		{"invalid no at", "not-an-email", RedactedValue},
		{"empty", "", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, MaskEmail(tc.input))
		})
	}
}

func TestMaskPhone(t *testing.T) {
	assert.Equal(t, "***4567", MaskPhone("+15551234567"))
	assert.Equal(t, "***", MaskPhone("1234"))
	assert.Equal(t, "", MaskPhone(""))
}

func TestSanitizeString(t *testing.T) {
	jwt := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U"
	assert.Equal(t, "token="+RedactedValue, SanitizeString("token="+jwt))
	assert.Equal(t, "Bearer "+RedactedValue, SanitizeString("Bearer supersecret.token.value"))
	assert.Equal(t, "contact e***@example.com", SanitizeString("contact elena@example.com"))
}

func TestSanitizeHeadersAndQuery(t *testing.T) {
	headers := http.Header{
		"Authorization": []string{"Bearer my-jwt-token"},
		"X-Api-Key":     []string{"secret-key-123"},
		"Content-Type":  []string{"application/json"},
	}
	sanitizedHeaders := SanitizeHeaders(headers)
	assert.Equal(t, RedactedValue, sanitizedHeaders["Authorization"])
	assert.Equal(t, RedactedValue, sanitizedHeaders["X-Api-Key"])
	assert.Equal(t, "application/json", sanitizedHeaders["Content-Type"])

	query := url.Values{
		"token":  []string{"abc123"},
		"email":  []string{"alice@example.com"},
		"status": []string{"active"},
	}
	sanitizedQuery := SanitizeQuery(query)
	assert.Equal(t, RedactedValue, sanitizedQuery["token"])
	assert.Equal(t, "a***@example.com", sanitizedQuery["email"])
	assert.Equal(t, "active", sanitizedQuery["status"])
}

func TestSanitizeJSON(t *testing.T) {
	raw := []byte(`{"email":"alice@example.com","password":"secret","nested":{"private_key":"SABC123"}}`)
	sanitized := string(SanitizeJSON(raw))
	assert.Contains(t, sanitized, `"email":"a***@example.com"`)
	assert.Contains(t, sanitized, `"password":"[REDACTED]"`)
	assert.Contains(t, sanitized, `"private_key":"[REDACTED]"`)
}

func TestParseLevel(t *testing.T) {
	assert.Equal(t, zapcore.DebugLevel, ParseLevel("debug"))
	assert.Equal(t, zapcore.InfoLevel, ParseLevel("info"))
	assert.Equal(t, zapcore.WarnLevel, ParseLevel("warn"))
	assert.Equal(t, zapcore.ErrorLevel, ParseLevel("ERROR"))
	assert.Equal(t, zapcore.InfoLevel, ParseLevel("unknown"))
}

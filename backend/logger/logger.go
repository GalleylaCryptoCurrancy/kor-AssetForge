package logger

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const RedactedValue = "[REDACTED]"

var (
	// sensitiveKeys lists lowercased key substrings whose values must always be redacted.
	sensitiveKeys = []string{
		"password",
		"passwd",
		"secret",
		"token",
		"jwt",
		"api_key",
		"apikey",
		"private_key",
		"secret_key",
		"authorization",
		"cookie",
		"set-cookie",
		"x-api-key",
		"x-csrf-token",
		"x-auth-token",
		"ssn",
		"credit_card",
		"cvv",
		"mnemonic",
		"seed",
		"stellar_secret",
	}

	jwtPattern           = regexp.MustCompile(`eyJ[A-Za-z0-9_-]+\.eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+`)
	bearerPattern        = regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9\-._~+/]+=*`)
	stellarSecretPattern = regexp.MustCompile(`\bS[A-Z2-7]{55}\b`)
	emailPattern         = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
)

// ParseLevel converts a string log level into a zapcore.Level, defaulting to InfoLevel.
func ParseLevel(level string) zapcore.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return zapcore.DebugLevel
	case "warn", "warning":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

// IsSensitiveKey reports whether key refers to a secret or credential field.
func IsSensitiveKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	if lower == "" {
		return false
	}
	for _, sensitive := range sensitiveKeys {
		if strings.Contains(lower, sensitive) {
			return true
		}
	}
	return false
}

// MaskEmail masks an email address as e***@domain.com while preserving the domain.
func MaskEmail(email string) string {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return ""
	}
	at := strings.IndexByte(trimmed, '@')
	if at <= 0 || at == len(trimmed)-1 {
		return RedactedValue
	}
	local := trimmed[:at]
	domain := trimmed[at+1:]
	return local[:1] + "***@" + domain
}

// MaskPhone masks a phone number, retaining at most the last four digits.
func MaskPhone(phone string) string {
	trimmed := strings.TrimSpace(phone)
	if trimmed == "" {
		return ""
	}
	if len(trimmed) <= 4 {
		return "***"
	}
	return "***" + trimmed[len(trimmed)-4:]
}

// MaskToken redacts tokens, keys, and secrets completely.
func MaskToken(_ string) string {
	return RedactedValue
}

// SanitizeString redacts inline JWTs, Bearer tokens, Stellar secret keys, and email PII.
func SanitizeString(input string) string {
	if input == "" {
		return ""
	}
	out := bearerPattern.ReplaceAllString(input, "Bearer "+RedactedValue)
	out = jwtPattern.ReplaceAllString(out, RedactedValue)
	out = stellarSecretPattern.ReplaceAllString(out, RedactedValue)
	out = emailPattern.ReplaceAllStringFunc(out, MaskEmail)
	return out
}

// RedactSensitive sanitizes a key/value pair based on key semantics and value patterns.
func RedactSensitive(key, value string) string {
	if IsSensitiveKey(key) {
		return RedactedValue
	}
	lower := strings.ToLower(strings.TrimSpace(key))
	if strings.Contains(lower, "email") {
		return MaskEmail(value)
	}
	if strings.Contains(lower, "phone") || strings.Contains(lower, "mobile") {
		return MaskPhone(value)
	}
	return SanitizeString(value)
}

// SafeField builds a zap.Field with automatic secret redaction and PII masking.
func SafeField(key, value string) zap.Field {
	return zap.String(key, RedactSensitive(key, value))
}

// SanitizeHeaders returns a sanitized copy of HTTP headers safe for structured logging.
func SanitizeHeaders(headers http.Header) map[string]string {
	if len(headers) == 0 {
		return nil
	}
	sanitized := make(map[string]string, len(headers))
	for k, vals := range headers {
		joined := strings.Join(vals, ", ")
		sanitized[k] = RedactSensitive(k, joined)
	}
	return sanitized
}

// SanitizeQuery returns a sanitized map of URL query parameters safe for logging.
func SanitizeQuery(values url.Values) map[string]string {
	if len(values) == 0 {
		return nil
	}
	sanitized := make(map[string]string, len(values))
	for k, vals := range values {
		joined := strings.Join(vals, ", ")
		sanitized[k] = RedactSensitive(k, joined)
	}
	return sanitized
}

// SanitizeMap recursively redacts sensitive keys and masks PII inside arbitrary maps.
func SanitizeMap(data map[string]interface{}) map[string]interface{} {
	if data == nil {
		return nil
	}
	out := make(map[string]interface{}, len(data))
	for k, v := range data {
		if IsSensitiveKey(k) {
			out[k] = RedactedValue
			continue
		}
		out[k] = sanitizeValue(k, v)
	}
	return out
}

// SanitizeJSON redacts sensitive keys and PII within a JSON payload.
func SanitizeJSON(body []byte) []byte {
	if len(body) == 0 {
		return nil
	}
	var parsed interface{}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return []byte(SanitizeString(string(body)))
	}
	sanitized := sanitizeValue("", parsed)
	encoded, err := json.Marshal(sanitized)
	if err != nil {
		return []byte(RedactedValue)
	}
	return encoded
}

func sanitizeValue(key string, v interface{}) interface{} {
	switch val := v.(type) {
	case map[string]interface{}:
		return SanitizeMap(val)
	case []interface{}:
		items := make([]interface{}, len(val))
		for i, item := range val {
			items[i] = sanitizeValue(key, item)
		}
		return items
	case string:
		return RedactSensitive(key, val)
	default:
		return v
	}
}

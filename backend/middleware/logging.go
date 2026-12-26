package middleware

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/parkerwinner/kor-AssetForge/logger"
)

const maxLoggedBodyBytes = 4096

type responseBodyCapture struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (r *responseBodyCapture) Write(b []byte) (int, error) {
	if r.body.Len() < maxLoggedBodyBytes {
		remaining := maxLoggedBodyBytes - r.body.Len()
		if len(b) > remaining {
			r.body.Write(b[:remaining])
		} else {
			r.body.Write(b)
		}
	}
	return r.ResponseWriter.Write(b)
}

// SanitizedRequestLogger logs HTTP requests and responses with automatic
// redaction of sensitive headers, query parameters, tokens, and PII.
func SanitizedRequestLogger(base *zap.Logger) gin.HandlerFunc {
	if base == nil {
		base = logger.MustNewLogger("kor-assetforge-api")
	}

	return func(c *gin.Context) {
		start := time.Now()

		requestID := c.GetString("request_id")
		if requestID == "" {
			requestID = uuid.New().String()
			c.Set("request_id", requestID)
			c.Header("X-Request-ID", requestID)
		}

		var sanitizedReqBody string
		if c.Request.Body != nil && c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			rawBody, err := io.ReadAll(io.LimitReader(c.Request.Body, maxLoggedBodyBytes))
			if err == nil && len(rawBody) > 0 {
				c.Request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(rawBody), c.Request.Body))
				sanitizedReqBody = string(logger.SanitizeJSON(rawBody))
			}
		}

		capture := &responseBodyCapture{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
		}
		c.Writer = capture

		c.Next()

		duration := time.Since(start)
		fields := []zap.Field{
			zap.String("request_id", requestID),
			zap.String("trace_id", TraceIDFromContext(c.Request.Context())),
			zap.String("span_id", SpanIDFromContext(c.Request.Context())),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.String("ip", c.ClientIP()),
			zap.Duration("duration", duration),
			zap.String("user_agent", logger.SanitizeString(c.Request.UserAgent())),
			zap.Any("headers", logger.SanitizeHeaders(c.Request.Header)),
		}

		if q := logger.SanitizeQuery(c.Request.URL.Query()); len(q) > 0 {
			fields = append(fields, zap.Any("query", q))
		}
		if sanitizedReqBody != "" {
			fields = append(fields, zap.String("request_body", sanitizedReqBody))
		}
		if capture.body.Len() > 0 && c.Writer.Status() >= http.StatusBadRequest {
			fields = append(fields, zap.String("response_body", string(logger.SanitizeJSON(capture.body.Bytes()))))
		}

		base.Info("HTTP Request", fields...)
	}
}

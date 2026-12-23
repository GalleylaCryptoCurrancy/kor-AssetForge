package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/parkerwinner/kor-AssetForge/config"
)

// GzipCompression returns a Gin middleware that compresses eligible HTTP responses
// using gzip when the client advertises support via Accept-Encoding.
//
// Complexity:
//   - Time: O(N) where N is response body length; writer allocation is O(1) amortized via sync.Pool.
//   - Space: O(1) per request (reused gzip.Writer buffers from pool).
func GzipCompression(cfg config.CompressionConfig) gin.HandlerFunc {
	if !cfg.Enabled {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	level := cfg.Level
	if level < gzip.BestSpeed || level > gzip.BestCompression {
		level = gzip.DefaultCompression
	}

	pool := &sync.Pool{
		New: func() interface{} {
			w, _ := gzip.NewWriterLevel(io.Discard, level)
			return w
		},
	}

	return func(c *gin.Context) {
		if !shouldCompressRequest(c.Request) {
			c.Next()
			return
		}

		gzWriter := pool.Get().(*gzip.Writer)
		gzWriter.Reset(c.Writer)

		origWriter := c.Writer
		gw := &gzipResponseWriter{
			ResponseWriter: origWriter,
			gz:             gzWriter,
			minSize:        cfg.MinSize,
		}
		c.Writer = gw

		defer func() {
			gw.close()
			gzWriter.Reset(io.Discard)
			pool.Put(gzWriter)
			c.Writer = origWriter
		}()

		c.Next()
	}
}

func shouldCompressRequest(r *http.Request) bool {
	if r.Method == http.MethodHead {
		return false
	}
	if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return false
	}
	acceptEncoding := r.Header.Get("Accept-Encoding")
	return strings.Contains(strings.ToLower(acceptEncoding), "gzip")
}

func isExcludedContentType(contentType string) bool {
	if contentType == "" {
		return false
	}
	ct := strings.ToLower(strings.Split(contentType, ";")[0])
	ct = strings.TrimSpace(ct)

	excludedPrefixes := []string{
		"image/",
		"video/",
		"audio/",
	}
	for _, prefix := range excludedPrefixes {
		if strings.HasPrefix(ct, prefix) {
			return true
		}
	}

	switch ct {
	case "application/zip",
		"application/gzip",
		"application/x-gzip",
		"application/x-bzip2",
		"application/x-7z-compressed",
		"application/pdf",
		"font/woff2":
		return true
	}
	return false
}

type gzipResponseWriter struct {
	gin.ResponseWriter
	gz          *gzip.Writer
	minSize     int
	buf         []byte
	wroteHeader bool
	useGzip     bool
	decided     bool
}

func (w *gzipResponseWriter) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	w.ResponseWriter.Header().Add("Vary", "Accept-Encoding")

	if code == http.StatusNoContent || code == http.StatusNotModified {
		w.decided = true
		w.useGzip = false
		w.ResponseWriter.WriteHeader(code)
		return
	}

	if isExcludedContentType(w.Header().Get("Content-Type")) {
		w.decided = true
		w.useGzip = false
		w.ResponseWriter.WriteHeader(code)
		return
	}

	w.ResponseWriter.WriteHeader(code)
}

func (w *gzipResponseWriter) Write(data []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}

	if w.decided {
		if w.useGzip {
			return w.gz.Write(data)
		}
		return w.ResponseWriter.Write(data)
	}

	if isExcludedContentType(w.Header().Get("Content-Type")) {
		w.decided = true
		w.useGzip = false
		return w.ResponseWriter.Write(data)
	}

	w.buf = append(w.buf, data...)
	if len(w.buf) >= w.minSize {
		w.enableGzip()
		n, err := w.gz.Write(w.buf)
		w.buf = nil
		if err != nil {
			return n, err
		}
		return len(data), nil
	}

	return len(data), nil
}

func (w *gzipResponseWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func (w *gzipResponseWriter) enableGzip() {
	w.decided = true
	w.useGzip = true
	w.Header().Del("Content-Length")
	w.Header().Set("Content-Encoding", "gzip")
}

func (w *gzipResponseWriter) close() {
	if !w.decided && len(w.buf) > 0 {
		// Response smaller than minSize: write uncompressed
		w.decided = true
		w.useGzip = false
		_, _ = w.ResponseWriter.Write(w.buf)
		w.buf = nil
		return
	}
	if w.useGzip {
		_ = w.gz.Close()
	}
}

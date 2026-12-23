package middleware

import (
	"compress/gzip"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// CompressionConfig controls the gzip response compression middleware.
//
// The zero value is not used directly; call LoadCompressionConfig for the
// environment-backed configuration or DefaultCompressionConfig for defaults.
type CompressionConfig struct {
	// Enabled turns compression on or off. When false the middleware is a
	// pass-through (it still emits "Vary: Accept-Encoding" so caches key
	// variants correctly if compression is enabled later).
	Enabled bool
	// Level is a compress/gzip level: gzip.DefaultCompression (-1),
	// gzip.BestSpeed (1) ... gzip.BestCompression (9). Out-of-range values
	// fall back to gzip.DefaultCompression.
	Level int
	// MinSize is the minimum response body size in bytes before compression
	// kicks in. Smaller bodies are sent as-is: gzip framing would not pay
	// for itself and buffering them only adds latency.
	MinSize int
}

// DefaultCompressionConfig returns the built-in defaults: enabled, default
// compression level (a CPU/size balance), 1 KiB minimum body size.
func DefaultCompressionConfig() CompressionConfig {
	return CompressionConfig{
		Enabled: true,
		Level:   gzip.DefaultCompression,
		MinSize: 1024,
	}
}

// LoadCompressionConfig reads compression settings from the environment:
//
//	COMPRESSION_ENABLED   "true"/"false" (default true)
//	COMPRESSION_LEVEL     gzip level -1..9 (default -1, i.e. default level)
//	COMPRESSION_MIN_SIZE  minimum body bytes to compress (default 1024)
//
// Invalid values are ignored and the default for that setting is kept, so a
// typo in the environment can never take the API down.
func LoadCompressionConfig() CompressionConfig {
	cfg := DefaultCompressionConfig()
	if v := strings.TrimSpace(os.Getenv("COMPRESSION_ENABLED")); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			cfg.Enabled = parsed
		}
	}
	if v := strings.TrimSpace(os.Getenv("COMPRESSION_LEVEL")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && validGzipLevel(parsed) {
			cfg.Level = parsed
		}
	}
	if v := strings.TrimSpace(os.Getenv("COMPRESSION_MIN_SIZE")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 0 {
			cfg.MinSize = parsed
		}
	}
	return cfg
}

func validGzipLevel(level int) bool {
	return level == gzip.DefaultCompression || level == gzip.HuffmanOnly ||
		(level >= gzip.BestSpeed && level <= gzip.BestCompression)
}

// compressibleContentTypes are the media types worth gzipping. Anything not
// listed here — images, video, audio, archives, PDFs, octet-stream, ... —
// is assumed already compressed (or incompressible) and sent untouched.
var compressibleContentTypes = map[string]bool{
	"application/json":         true,
	"application/javascript":   true,
	"application/x-javascript": true,
	"application/xml":          true,
	"application/xhtml+xml":    true,
	"application/rss+xml":      true,
	"application/atom+xml":     true,
	"image/svg+xml":            true,
}

func isCompressibleContentType(contentType string) bool {
	mediaType := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if strings.HasPrefix(mediaType, "text/") {
		// text/event-stream is server-sent events: buffering it for a size
		// decision would break streaming, so never compress it.
		return mediaType != "text/event-stream"
	}
	return compressibleContentTypes[mediaType]
}

// acceptsGzip reports whether the request's Accept-Encoding header allows a
// gzip response, honouring q-values ("gzip;q=0" means no, "*" covers gzip
// unless gzip is explicitly refused).
func acceptsGzip(header string) bool {
	if strings.TrimSpace(header) == "" {
		return false
	}
	gzipQ, starQ := -1.0, -1.0
	for _, part := range strings.Split(header, ",") {
		segments := strings.Split(part, ";")
		token := strings.ToLower(strings.TrimSpace(segments[0]))
		q := 1.0
		for _, param := range segments[1:] {
			param = strings.TrimSpace(param)
			if strings.HasPrefix(param, "q=") {
				if parsed, err := strconv.ParseFloat(strings.TrimPrefix(param, "q="), 64); err == nil {
					q = parsed
				}
			}
		}
		switch token {
		case "gzip":
			gzipQ = q
		case "*":
			starQ = q
		}
	}
	if gzipQ >= 0 {
		return gzipQ > 0
	}
	return starQ > 0
}

// Compression returns middleware that gzip-compresses eligible responses.
//
// A response is compressed only when all of these hold:
//   - compression is enabled and the client sent "Accept-Encoding: gzip"
//     (q-values respected);
//   - the body is at least MinSize bytes;
//   - the Content-Type is text/JSON-like (see compressibleContentTypes);
//   - the handler did not already set Content-Encoding or Content-Range;
//   - the status is not 204/304 and the request is not a WebSocket upgrade
//     or a Range request.
//
// "Vary: Accept-Encoding" is always added so shared caches store the plain
// and gzipped variants separately. When compression is applied,
// Content-Length is dropped (the compressed length is not known up front)
// and a strong ETag is weakened, since the bytes on the wire changed.
//
// Wire it once in the router, outermost so it sees the final body:
//
//	router.Use(middleware.Compression(middleware.LoadCompressionConfig()))
func Compression(cfg CompressionConfig) gin.HandlerFunc {
	if !validGzipLevel(cfg.Level) {
		cfg.Level = gzip.DefaultCompression
	}
	if cfg.MinSize < 0 {
		cfg.MinSize = 0
	}
	// Pool gzip writers: each one carries sizeable internal buffers, and
	// allocating one per request would dwarf the CPU saved on the wire.
	pool := &sync.Pool{New: func() any {
		// Level was validated above, so this cannot fail.
		writer, _ := gzip.NewWriterLevel(nil, cfg.Level)
		return writer
	}}
	return func(c *gin.Context) {
		ensureVaryAcceptEncoding(c.Writer.Header())
		if !cfg.Enabled || !acceptsGzip(c.GetHeader("Accept-Encoding")) ||
			c.GetHeader("Range") != "" || isWebSocketUpgrade(c.Request) {
			c.Next()
			return
		}
		writer := &compressionWriter{
			ResponseWriter: c.Writer,
			cfg:            cfg,
			pool:           pool,
			status:         http.StatusOK,
			buffer:         make([]byte, 0, cfg.MinSize),
		}
		c.Writer = writer
		c.Next()
		writer.finish()
	}
}

func isWebSocketUpgrade(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket") ||
		r.Header.Get("Sec-WebSocket-Key") != ""
}

// compressionWriter buffers the start of the body until it can decide
// whether compression pays off (size + content type), then either streams
// through gzip or flushes the buffer untouched.
type compressionWriter struct {
	gin.ResponseWriter
	cfg  CompressionConfig
	pool *sync.Pool

	status      int
	wroteHeader bool // status forwarded to the underlying writer
	decided     bool // compress-or-not decision made
	compress    bool
	gz          *gzip.Writer
	buffer      []byte
	size        int // logical (pre-compression) bytes written by the handler
}

func (w *compressionWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.status = status
	// Forwarding is deferred until the compression decision, because
	// Content-Encoding must be set before the header goes out.
}

func (w *compressionWriter) WriteHeaderNow() {
	if !w.wroteHeader {
		w.wroteHeader = true
		w.ResponseWriter.WriteHeader(w.status)
	}
}

func (w *compressionWriter) Written() bool {
	return w.wroteHeader || w.size > 0
}

func (w *compressionWriter) Size() int {
	return w.size
}

func (w *compressionWriter) Status() int {
	return w.status
}

// decideLocked makes the compress-or-not call once enough bytes are buffered
// (or the handler is done) and prepares headers accordingly.
func (w *compressionWriter) decide(final bool) {
	if w.decided {
		return
	}
	if !final && len(w.buffer) < w.cfg.MinSize {
		return // keep buffering; not enough evidence yet
	}
	w.decided = true
	header := w.Header()
	w.compress = len(w.buffer) > 0 && len(w.buffer) >= w.cfg.MinSize &&
		w.status != http.StatusNoContent &&
		w.status != http.StatusNotModified &&
		header.Get("Content-Encoding") == "" &&
		header.Get("Content-Range") == "" &&
		isCompressibleContentType(header.Get("Content-Type"))
	if w.compress {
		header.Set("Content-Encoding", "gzip")
		header.Del("Content-Length")
		if etag := header.Get("ETag"); etag != "" && !strings.HasPrefix(etag, "W/") {
			header.Set("ETag", "W/"+etag)
		}
	}
	ensureVaryAcceptEncoding(header)
	w.WriteHeaderNow()
	if w.compress {
		w.gz = w.pool.Get().(*gzip.Writer)
		w.gz.Reset(w.ResponseWriter)
		_, _ = w.gz.Write(w.buffer)
	} else if len(w.buffer) > 0 {
		_, _ = w.ResponseWriter.Write(w.buffer)
	}
	w.buffer = nil
}

func (w *compressionWriter) Write(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}
	w.size += len(data)
	if !w.decided {
		w.buffer = append(w.buffer, data...)
		w.decide(false)
		return len(data), nil
	}
	if w.compress {
		return w.gz.Write(data)
	}
	return w.ResponseWriter.Write(data)
}

func (w *compressionWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

// Flush pushes buffered/compressed bytes to the client. Flushing before the
// size threshold is reached forces the decision with what we have, which
// preserves streaming semantics at the cost of possibly skipping compression.
func (w *compressionWriter) Flush() {
	w.decide(true)
	if w.gz != nil {
		_ = w.gz.Flush()
	}
	w.ResponseWriter.Flush()
}

// finish is called after the handler chain returns: flush any buffered body
// and close the gzip stream so the trailer (CRC + size) is written.
func (w *compressionWriter) finish() {
	w.decide(true)
	if w.gz != nil {
		_ = w.gz.Close()
		w.pool.Put(w.gz)
		w.gz = nil
	}
}

// ensureVaryAcceptEncoding appends Accept-Encoding to the Vary header unless
// it is already listed, without clobbering values set by other middleware
// (e.g. CORS sets "Vary: Origin").
func ensureVaryAcceptEncoding(header http.Header) {
	for _, value := range header.Values("Vary") {
		for _, token := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(token), "Accept-Encoding") {
				return
			}
		}
	}
	header.Add("Vary", "Accept-Encoding")
}

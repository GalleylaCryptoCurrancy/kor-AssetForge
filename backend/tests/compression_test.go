package tests

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/parkerwinner/kor-AssetForge/config"
	"github.com/parkerwinner/kor-AssetForge/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGzipCompression_CompressesLargeJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.GzipCompression(config.CompressionConfig{
		Enabled: true,
		Level:   5,
		MinSize: 256,
	}))

	largePayload := strings.Repeat(`{"id":1,"name":"AssetForge Token","symbol":"AFT"},`, 50)
	r.GET("/api/v1/assets", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", []byte("["+largePayload+"]"))
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/assets", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "gzip", w.Header().Get("Content-Encoding"))
	assert.Contains(t, w.Header().Get("Vary"), "Accept-Encoding")
	assert.Less(t, w.Body.Len(), len(largePayload)/2, "expected >50%% compression ratio")

	gr, err := gzip.NewReader(w.Body)
	require.NoError(t, err)
	defer gr.Close()
	decompressed, err := io.ReadAll(gr)
	require.NoError(t, err)
	assert.Equal(t, "["+largePayload+"]", string(decompressed))
}

func TestGzipCompression_SkipsWithoutAcceptEncoding(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.GzipCompression(config.CompressionConfig{
		Enabled: true,
		Level:   5,
		MinSize: 10,
	}))
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, strings.Repeat("hello world ", 20))
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, w.Header().Get("Content-Encoding"))
}

func TestGzipCompression_SkipsAlreadyCompressedContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.GzipCompression(config.CompressionConfig{
		Enabled: true,
		Level:   5,
		MinSize: 10,
	}))
	r.GET("/image.png", func(c *gin.Context) {
		c.Data(http.StatusOK, "image/png", []byte(strings.Repeat("PNGDATA", 100)))
	})

	req := httptest.NewRequest(http.MethodGet, "/image.png", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, w.Header().Get("Content-Encoding"))
}

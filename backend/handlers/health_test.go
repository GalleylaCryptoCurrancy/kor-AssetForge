package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/parkerwinner/kor-AssetForge/testutil"
)

func TestHealthHandler_LivenessCheck(t *testing.T) {
	db := testutil.NewTestDB(t)
	h := NewHealthHandler(db, nil, nil)

	r := testutil.NewTestRouter()
	r.GET("/health", h.LivenessCheck)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var body map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "up", body["status"])
	assert.NotEmpty(t, body["timestamp"])
}

func TestHealthHandler_ReadinessCheck(t *testing.T) {
	db := testutil.NewTestDB(t)
	h := NewHealthHandler(db, nil, nil)

	r := testutil.NewTestRouter()
	r.GET("/health/ready", h.ReadinessCheck)

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Contains(t, []int{http.StatusOK, http.StatusServiceUnavailable}, w.Code)
}

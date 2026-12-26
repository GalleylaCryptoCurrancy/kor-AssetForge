package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/parkerwinner/kor-AssetForge/testutil"
)

func TestWatchlistHandler_CRUDAndVisibility(t *testing.T) {
	db := testutil.NewTestDB(t, &models.Asset{}, &models.Watchlist{}, &models.WatchlistItem{})
	h := NewWatchlistHandler(db)

	var currentUser uint = 1
	r := testutil.NewTestRouter()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", currentUser)
		c.Next()
	})
	r.POST("/watchlists", h.CreateWatchlist)
	r.GET("/watchlists", h.ListWatchlists)
	r.GET("/watchlists/:id", h.GetWatchlist)

	payload := bytes.NewBufferString(`{"name":"Real Estate","description":"Top picks","is_public":false}`)
	req := httptest.NewRequest(http.MethodPost, "/watchlists", payload)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var created struct {
		Success bool             `json:"success"`
		Data    models.Watchlist `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	assert.True(t, created.Success)
	assert.Equal(t, "Real Estate", created.Data.Name)

	// Owner can read private watchlist
	reqGet := httptest.NewRequest(http.MethodGet, "/watchlists/1", nil)
	wGet := httptest.NewRecorder()
	r.ServeHTTP(wGet, reqGet)
	assert.Equal(t, http.StatusOK, wGet.Code)

	// Another user is forbidden from reading private watchlist
	currentUser = 2
	reqForbidden := httptest.NewRequest(http.MethodGet, "/watchlists/1", nil)
	wForbidden := httptest.NewRecorder()
	r.ServeHTTP(wForbidden, reqForbidden)
	assert.Equal(t, http.StatusForbidden, wForbidden.Code)
}

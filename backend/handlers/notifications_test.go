package handlers

import (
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

func TestNotificationHandler_ListAndMarkRead(t *testing.T) {
	db := testutil.NewTestDB(t, &models.Notification{}, &models.NotificationPreference{})
	require.NoError(t, db.Create(&models.Notification{
		UserID: 7,
		Type:   models.NotificationType("system"),
		Title:  "Welcome",
		Body:   "Account ready",
		Read:   false,
	}).Error)
	require.NoError(t, db.Create(&models.Notification{
		UserID: 7,
		Type:   models.NotificationType("system"),
		Title:  "Already read",
		Body:   "Old notice",
		Read:   true,
	}).Error)

	h := NewNotificationHandler(db)
	r := testutil.NewTestRouter()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", uint(7))
		c.Next()
	})
	r.GET("/notifications", h.ListNotifications)
	r.PUT("/notifications/read-all", h.MarkAllRead)
	r.GET("/notifications/preferences", h.GetPreferences)

	req := httptest.NewRequest(http.MethodGet, "/notifications?unread_only=true", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var unread []models.Notification
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &unread))
	assert.Len(t, unread, 1)
	assert.Equal(t, "Welcome", unread[0].Title)

	reqMark := httptest.NewRequest(http.MethodPut, "/notifications/read-all", nil)
	wMark := httptest.NewRecorder()
	r.ServeHTTP(wMark, reqMark)
	assert.Equal(t, http.StatusOK, wMark.Code)
	assert.Contains(t, wMark.Body.String(), `"updated":1`)

	reqPrefs := httptest.NewRequest(http.MethodGet, "/notifications/preferences", nil)
	wPrefs := httptest.NewRecorder()
	r.ServeHTTP(wPrefs, reqPrefs)
	assert.Equal(t, http.StatusOK, wPrefs.Code)
}

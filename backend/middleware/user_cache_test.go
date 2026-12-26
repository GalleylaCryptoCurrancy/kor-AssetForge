package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/parkerwinner/kor-AssetForge/utils"
	"github.com/stretchr/testify/require"
)

func userCacheRouter(cm *utils.CacheManager, calls *int) *gin.Engine {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if id, err := strconv.Atoi(c.GetHeader("X-User")); err == nil {
			c.Set("user_id", uint(id))
		}
	})
	r.GET("/profile", UserHTTPCache(cm, time.Hour), func(c *gin.Context) {
		*calls++
		c.JSON(http.StatusOK, gin.H{"user": c.GetUint("user_id"), "call": *calls})
	})
	return r
}

func getProfile(r *gin.Engine, user string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/profile", nil)
	if user != "" {
		req.Header.Set("X-User", user)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestUserHTTPCacheIsPerUser(t *testing.T) {
	cm := utils.NewCacheManager(nil)
	calls := 0
	r := userCacheRouter(cm, &calls)

	first := getProfile(r, "1")
	require.Equal(t, "MISS", first.Header().Get("X-Cache"))
	again := getProfile(r, "1")
	require.Equal(t, "HIT", again.Header().Get("X-Cache"))
	require.JSONEq(t, first.Body.String(), again.Body.String())

	other := getProfile(r, "2")
	require.Equal(t, "MISS", other.Header().Get("X-Cache"))
	require.JSONEq(t, `{"user":2,"call":2}`, other.Body.String())
	require.Equal(t, 2, calls)

	_, err := cm.Get(context.Background(), utils.UserCacheKeyPrefix(1)+":/profile")
	require.NoError(t, err)
}

func TestUserHTTPCacheSkipsAnonymous(t *testing.T) {
	cm := utils.NewCacheManager(nil)
	calls := 0
	r := userCacheRouter(cm, &calls)

	getProfile(r, "")
	w := getProfile(r, "")

	require.Empty(t, w.Header().Get("X-Cache"))
	require.Equal(t, 2, calls)
}

func TestUserHTTPCacheRefetchesAfterInvalidation(t *testing.T) {
	cm := utils.NewCacheManager(nil)
	calls := 0
	r := userCacheRouter(cm, &calls)
	getProfile(r, "7")

	require.NoError(t, cm.Invalidate(context.Background(), utils.UserCacheKeyPrefix(7)+":*"))

	w := getProfile(r, "7")
	require.Equal(t, "MISS", w.Header().Get("X-Cache"))
	require.Equal(t, 2, calls)
}

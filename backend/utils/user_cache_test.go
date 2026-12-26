package utils

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/parkerwinner/kor-AssetForge/metrics"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type cacheTestUser struct {
	ID   uint
	Name string
}

func (cacheTestUser) TableName() string { return "users" }

type cacheTestOther struct {
	ID   uint
	Name string
}

func newUserCacheFixture(t *testing.T) (*gorm.DB, *CacheManager) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&cacheTestUser{}, &cacheTestOther{}))
	require.NoError(t, db.Create(&[]cacheTestUser{{ID: 1, Name: "a"}, {ID: 2, Name: "b"}}).Error)
	cm := NewCacheManager(nil)
	require.NoError(t, RegisterUserCacheInvalidation(db, cm))
	return db, cm
}

func seedProfiles(t *testing.T, cm *CacheManager) {
	t.Helper()
	ctx := context.Background()
	for _, id := range []uint{1, 2} {
		require.NoError(t, cm.Set(ctx, UserCacheKeyPrefix(id)+":/api/v1/profile", []byte(`{}`), time.Hour))
	}
}

func cached(cm *CacheManager, id uint) bool {
	_, err := cm.Get(context.Background(), UserCacheKeyPrefix(id)+":/api/v1/profile")
	return err == nil
}

func TestUserCacheInvalidatedForUpdatedUserOnly(t *testing.T) {
	db, cm := newUserCacheFixture(t)
	seedProfiles(t, cm)

	require.NoError(t, db.Model(&cacheTestUser{ID: 1}).Update("name", "changed").Error)

	require.False(t, cached(cm, 1))
	require.True(t, cached(cm, 2))
}

func TestUserCacheInvalidatedOnSave(t *testing.T) {
	db, cm := newUserCacheFixture(t)
	seedProfiles(t, cm)

	require.NoError(t, db.Save(&cacheTestUser{ID: 2, Name: "saved"}).Error)

	require.True(t, cached(cm, 1))
	require.False(t, cached(cm, 2))
}

func TestUserCacheClearedWhenUserUnknown(t *testing.T) {
	db, cm := newUserCacheFixture(t)
	seedProfiles(t, cm)

	require.NoError(t, db.Model(&cacheTestUser{}).Where("id IN ?", []uint{1, 2}).Update("name", "bulk").Error)

	require.False(t, cached(cm, 1))
	require.False(t, cached(cm, 2))
}

func TestUserCacheInvalidatedOnDelete(t *testing.T) {
	db, cm := newUserCacheFixture(t)
	seedProfiles(t, cm)

	require.NoError(t, db.Delete(&cacheTestUser{ID: 1}).Error)

	require.False(t, cached(cm, 1))
	require.True(t, cached(cm, 2))
}

func TestUserCacheKeptForOtherTablesAndFailedWrites(t *testing.T) {
	db, cm := newUserCacheFixture(t)
	seedProfiles(t, cm)

	require.NoError(t, db.Create(&cacheTestOther{ID: 1, Name: "x"}).Error)
	require.NoError(t, db.Model(&cacheTestOther{ID: 1}).Update("name", "y").Error)
	require.Error(t, db.Model(&cacheTestUser{ID: 1}).Update("missing_column", "z").Error)

	require.True(t, cached(cm, 1))
	require.True(t, cached(cm, 2))
}

func TestCacheManagerExportsPrometheusHitsAndMisses(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()
	cm := NewCacheManager(client)
	ctx := context.Background()

	l1Hits := testutil.ToFloat64(metrics.CacheHits.WithLabelValues("l1"))
	l1Misses := testutil.ToFloat64(metrics.CacheMisses.WithLabelValues("l1"))
	redisHits := testutil.ToFloat64(metrics.CacheHits.WithLabelValues("redis"))
	redisMisses := testutil.ToFloat64(metrics.CacheMisses.WithLabelValues("redis"))

	_, err = cm.Get(ctx, "metrics:key")
	require.ErrorIs(t, err, ErrCacheMiss)
	require.Equal(t, l1Misses+1, testutil.ToFloat64(metrics.CacheMisses.WithLabelValues("l1")))
	require.Equal(t, redisMisses+1, testutil.ToFloat64(metrics.CacheMisses.WithLabelValues("redis")))

	require.NoError(t, cm.Set(ctx, "metrics:key", []byte("v"), time.Minute))
	_, err = cm.Get(ctx, "metrics:key")
	require.NoError(t, err)
	require.Equal(t, l1Hits+1, testutil.ToFloat64(metrics.CacheHits.WithLabelValues("l1")))

	cm.l1.Delete("metrics:key")
	_, err = cm.Get(ctx, "metrics:key")
	require.NoError(t, err)
	require.Equal(t, redisHits+1, testutil.ToFloat64(metrics.CacheHits.WithLabelValues("redis")))
}

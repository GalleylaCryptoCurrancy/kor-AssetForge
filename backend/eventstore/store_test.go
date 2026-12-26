package eventstore

import (
	"context"
	"testing"

	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestAppendHistoryAndRebuild(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:eventstore_test?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.AssetEvent{}))

	store := New(db)
	ctx := context.Background()

	created, err := store.Append(ctx, 7, models.AssetCreated, map[string]any{
		"name": "Gallery", "symbol": "ART", "asset_type": "art",
		"owner_address": "GOLD", "total_supply": float64(100),
	}, nil, "")
	require.NoError(t, err)
	require.Equal(t, uint64(1), created.Sequence)

	_, err = store.Append(ctx, 7, models.OwnershipTransferred, map[string]any{
		"from_address": "GOLD", "to_address": "GNEW",
	}, nil, "")
	require.NoError(t, err)

	history, err := store.History(ctx, 7, 100, 0)
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, models.AssetCreated, history[0].EventType)
	require.Equal(t, models.OwnershipTransferred, history[1].EventType)

	project, err := store.Rebuild(ctx, 7)
	require.NoError(t, err)
	require.Equal(t, "GNEW", project.OwnerAddress)
	require.Equal(t, "ART", project.Symbol)
}

func TestRejectUnsupportedEventVersion(t *testing.T) {
	store := &Store{}
	err := store.Validate(models.AssetEvent{EventType: models.AssetCreated, EventVersion: 99})
	require.Error(t, err)
}

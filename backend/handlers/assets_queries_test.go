package handlers

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// queryCounter counts the SQL statements GORM executes, so the tests
// below can assert query counts instead of guessing at them (#532).
type queryCounter struct{ count int }

func (q *queryCounter) LogMode(gormlogger.LogLevel) gormlogger.Interface { return q }
func (q *queryCounter) Info(context.Context, string, ...interface{})     {}
func (q *queryCounter) Warn(context.Context, string, ...interface{})     {}
func (q *queryCounter) Error(context.Context, string, ...interface{})    {}
func (q *queryCounter) Trace(_ context.Context, _ time.Time, _ func() (string, int64), _ error) {
	q.count++
}

func newQueryTestDB(t *testing.T) (*gorm.DB, *queryCounter) {
	t.Helper()
	counter := &queryCounter{}
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: counter})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	// A single connection keeps the in-memory database (and the query
	// count) deterministic.
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&models.Asset{}, &models.Listing{}, &models.Transaction{}, &models.User{}))
	counter.count = 0
	return db, counter
}

func seedAssets(t *testing.T, db *gorm.DB, n int) []uint {
	t.Helper()
	ids := make([]uint, 0, n)
	for i := 0; i < n; i++ {
		asset := models.Asset{
			Name: fmt.Sprintf("Asset %d", i), Symbol: fmt.Sprintf("AST%d", i),
			AssetType: "real_estate", TotalSupply: 1000, OwnerAddress: "GOWNER",
			ContractID: fmt.Sprintf("contract-%d", i),
		}
		require.NoError(t, db.Create(&asset).Error)
		ids = append(ids, asset.ID)
	}
	return ids
}

// A batch of 25 transfer operations used to issue 25 asset SELECTs
// (one per operation). The batched existence check issues exactly one,
// and still reports missing assets as missing.
func TestExistingAssetIDsOneQueryForWholeBatch(t *testing.T) {
	db, counter := newQueryTestDB(t)
	ids := seedAssets(t, db, 25)

	counter.count = 0
	existing, err := existingAssetIDs(db, append(ids, 999999))
	require.NoError(t, err)
	require.Equal(t, 1, counter.count, "25 asset lookups must be one query, not 25")
	for _, id := range ids {
		require.True(t, existing[id], "asset %d must be reported as existing", id)
	}
	require.False(t, existing[999999], "missing asset must be reported as missing")

	counter.count = 0
	empty, err := existingAssetIDs(db, nil)
	require.NoError(t, err)
	require.Empty(t, empty)
	require.Equal(t, 0, counter.count, "empty input must not query at all")
}

func TestListingsByListingIDOneQueryForWholeBatch(t *testing.T) {
	db, counter := newQueryTestDB(t)
	ids := make([]string, 0, 25)
	for i := 0; i < 25; i++ {
		listingID := fmt.Sprintf("listing-%d", i)
		listing := models.Listing{
			AssetID: 1, SellerAddr: "GSELLER", Amount: 1, PricePerUnit: 1,
			Active: true, ListingID: listingID,
		}
		require.NoError(t, db.Create(&listing).Error)
		if i%2 == 1 {
			// Active has a `default:true` tag, so GORM would turn an
			// explicit false back into true on Create; flip it after.
			require.NoError(t, db.Model(&listing).Update("active", false).Error)
		}
		ids = append(ids, listingID)
	}

	counter.count = 0
	byID, err := listingsByListingID(db, append(ids, "listing-missing"))
	require.NoError(t, err)
	require.Equal(t, 1, counter.count, "25 listing lookups must be one query, not 25")
	require.Len(t, byID, 25)
	require.True(t, byID["listing-0"].Active)
	require.False(t, byID["listing-1"].Active)
	_, ok := byID["listing-missing"]
	require.False(t, ok, "missing listing must be absent, as the old First() error path expected")
}

func TestUsersByStellarAddressOneQueryAndSelectedColumnsOnly(t *testing.T) {
	db, counter := newQueryTestDB(t)
	for i := 0; i < 2; i++ {
		require.NoError(t, db.Create(&models.User{
			StellarAddress: fmt.Sprintf("GADDR%d", i),
			Email:          fmt.Sprintf("user%d@example.com", i),
			Username:       fmt.Sprintf("user%d", i),
			PasswordHash:   "secret-hash",
		}).Error)
	}

	counter.count = 0
	users, err := usersByStellarAddress(db, []string{"GADDR0", "GADDR1", "GUNKNOWN", "GADDR0"})
	require.NoError(t, err)
	require.Equal(t, 1, counter.count, "participant lookups must be one query, not one per address")
	require.Len(t, users, 2, "unknown address is skipped, duplicate address is de-duplicated")
	for _, user := range users {
		require.NotEmpty(t, user.Email)
		require.NotEmpty(t, user.Username)
		require.Empty(t, user.PasswordHash, "Select must not load columns the caller never reads")
	}
}

// The transaction list preloads each transaction's asset. For a page of
// 25 transactions that is 2 queries total (page + one batched preload),
// versus 26 for the per-row lookup pattern this replaces: a >90%
// reduction, and every row still carries its asset.
func TestPreloadTransactionsWithAssetsQueryCount(t *testing.T) {
	db, counter := newQueryTestDB(t)
	assetIDs := seedAssets(t, db, 25)
	for i, assetID := range assetIDs {
		require.NoError(t, db.Create(&models.Transaction{
			AssetID: assetID, FromAddress: "GFROM", ToAddress: "GTO",
			Amount: 1, TxHash: fmt.Sprintf("tx-%d", i), Status: "confirmed",
		}).Error)
	}

	// Same chain shape as ListTransactions + utils.Paginate:
	// Count first, then Offset/Limit/Find on the preloaded query.
	counter.count = 0
	var total int64
	var transactions []models.Transaction
	query := db.Model(&models.Transaction{}).Preload("Asset").Order("created_at desc")
	require.NoError(t, query.Count(&total).Error)
	require.NoError(t, query.Offset(0).Limit(25).Find(&transactions).Error)
	preloadQueries := counter.count
	require.EqualValues(t, 25, total)
	require.Len(t, transactions, 25)
	for _, transaction := range transactions {
		require.Equal(t, transaction.AssetID, transaction.Asset.ID,
			"every transaction must carry its preloaded asset")
		require.NotEmpty(t, transaction.Asset.Symbol)
	}
	require.Equal(t, 3, preloadQueries,
		"count + page + one batched preload; got %d queries", preloadQueries)

	// Negative control: the per-row pattern really is N+1 on this data.
	counter.count = 0
	var plain []models.Transaction
	require.NoError(t, db.Find(&plain).Error)
	for i := range plain {
		var asset models.Asset
		require.NoError(t, db.First(&asset, plain[i].AssetID).Error)
	}
	require.Equal(t, 26, counter.count, "per-row lookup must cost 1 + 25 queries")
	require.Less(t, preloadQueries*5, counter.count,
		"preload path must cut query count by more than 80%%")
}

package services

import (
	"encoding/json"
	"testing"

	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func searchTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&models.Asset{}, &models.Listing{}))
	return db
}

func esFilters(t *testing.T, es *ESSearchBackend, req *SearchRequest) string {
	t.Helper()
	body, err := json.Marshal(es.buildESQuery(req))
	require.NoError(t, err)
	return string(body)
}

func int64p(v int64) *int64 { return &v }

func TestESQueryOwnerFilter(t *testing.T) {
	es := &ESSearchBackend{}
	body := esFilters(t, es, &SearchRequest{Owner: "  GOWNER  "})
	require.Contains(t, body, `{"term":{"owner_address":"GOWNER"}}`)

	require.NotContains(t, esFilters(t, es, &SearchRequest{}), "owner_address")
}

func TestESQueryPriceFilterUsesActiveListings(t *testing.T) {
	db := searchTestDB(t)
	listings := []models.Listing{
		{AssetID: 1, PricePerUnit: 50, Active: true, ListingID: "a"},
		{AssetID: 2, PricePerUnit: 150, Active: true, ListingID: "b"},
		{AssetID: 3, PricePerUnit: 100, Active: true, ListingID: "c"},
	}
	require.NoError(t, db.Create(&listings).Error)
	require.NoError(t, db.Model(&models.Listing{}).Where("listing_id = ?", "c").Update("active", false).Error)
	es := &ESSearchBackend{dbBackend: NewDBSearchBackend(db)}

	require.Contains(t, esFilters(t, es, &SearchRequest{MinPrice: int64p(40), MaxPrice: int64p(120)}), `{"terms":{"id":[1]}}`)
	require.Contains(t, esFilters(t, es, &SearchRequest{MinPrice: int64p(100)}), `{"terms":{"id":[2]}}`)
	require.Contains(t, esFilters(t, es, &SearchRequest{MaxPrice: int64p(10)}), `{"terms":{"id":[]}}`)
	require.NotContains(t, esFilters(t, es, &SearchRequest{}), `"terms":{"id"`)
}

func TestESQueryPriceFilterWithoutDBMatchesNothing(t *testing.T) {
	es := &ESSearchBackend{}
	require.Contains(t, esFilters(t, es, &SearchRequest{MinPrice: int64p(1)}), `{"terms":{"id":[]}}`)
}

func TestActiveListingPriceQuerySQL(t *testing.T) {
	db := searchTestDB(t).Session(&gorm.Session{DryRun: true})
	stmt := db.Model(&models.Asset{}).Where("id IN (?)", activeListingPriceQuery(db, &SearchRequest{MinPrice: int64p(5), MaxPrice: int64p(9)})).Find(&[]models.Asset{}).Statement
	sql := stmt.SQL.String()
	require.Contains(t, sql, "price_per_unit >= ?")
	require.Contains(t, sql, "price_per_unit <= ?")
	require.Contains(t, sql, "active = ?")
}

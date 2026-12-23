package database

import "gorm.io/gorm"

// GetAssetsWithOwners uses Preload to fetch assets and their owners efficiently
func GetAssetsWithOwners(db *gorm.DB) []map[string]interface{} {
	var assets []map[string]interface{}
	
	// Use Preload to avoid N+1 queries
	db.Preload("Owner").
		Select("assets.id", "assets.name", "assets.price", "assets.owner_id").
		Find(&assets)
	
	return assets
}

// GetMarketplaceListingsWithDetails fetches listings with owner and asset data
func GetMarketplaceListingsWithDetails(db *gorm.DB) []map[string]interface{} {
	var listings []map[string]interface{}
	
	// Use Joins and Preload for efficient loading
	db.Joins("LEFT JOIN assets ON listings.asset_id = assets.id").
		Joins("LEFT JOIN users ON assets.owner_id = users.id").
		Preload("Asset").
		Preload("Asset.Owner").
		Select("listings.id", "listings.price", "listings.created_at", "assets.name", "users.username").
		Find(&listings)
	
	return listings
}

// GetUserTransactionHistory fetches user transactions with related data
func GetUserTransactionHistory(db *gorm.DB, userID string) []map[string]interface{} {
	var transactions []map[string]interface{}
	
	db.Where("user_id = ? OR recipient_id = ?", userID, userID).
		Preload("Asset").
		Preload("Asset.Owner").
		Order("created_at DESC").
		Find(&transactions)
	
	return transactions
}

// OptimizedAssetQuery combines multiple filters efficiently
func OptimizedAssetQuery(db *gorm.DB, filters map[string]interface{}) []map[string]interface{} {
	var assets []map[string]interface{}
	
	query := db.Preload("Owner")
	
	if name, ok := filters["name"]; ok {
		query = query.Where("name ILIKE ?", "%"+name.(string)+"%")
	}
	if minPrice, ok := filters["min_price"]; ok {
		query = query.Where("price >= ?", minPrice)
	}
	if maxPrice, ok := filters["max_price"]; ok {
		query = query.Where("price <= ?", maxPrice)
	}
	
	query.Find(&assets)
	return assets
}

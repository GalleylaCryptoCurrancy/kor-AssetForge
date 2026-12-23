package handlers

import (
	"github.com/parkerwinner/kor-AssetForge/models"
	"gorm.io/gorm"
)

// Batched lookups for the asset handlers (#532).
//
// The handlers used to resolve related rows one at a time inside loops
// (one SELECT per batch operation, one SELECT per notification
// participant), which is the classic N+1 pattern: the query count grew
// linearly with the input size. Each helper below resolves a whole set
// of keys with a single `WHERE key IN (...)` query, selecting only the
// columns the caller actually reads. An empty key set issues no query
// at all. See docs/DATABASE_OPTIMIZATION.md for the pattern and the
// query-count tests that guard it.

// existingAssetIDs reports which of ids exist, in one query. Only the
// id column is selected: callers use this purely as an existence check.
func existingAssetIDs(db *gorm.DB, ids []uint) (map[uint]bool, error) {
	existing := make(map[uint]bool, len(ids))
	unique := uniqueUint(ids)
	if len(unique) == 0 {
		return existing, nil
	}
	var found []models.Asset
	if err := db.Select("id").Where("id IN ?", unique).Find(&found).Error; err != nil {
		return nil, err
	}
	for _, asset := range found {
		existing[asset.ID] = true
	}
	return existing, nil
}

// listingsByListingID loads the listings named by listingIDs in one
// query, keyed by their on-chain listing id. Only listing_id and
// active are selected, which is all the batch cancel path reads; do
// not rely on other fields of the returned structs being populated.
func listingsByListingID(db *gorm.DB, listingIDs []string) (map[string]models.Listing, error) {
	byID := make(map[string]models.Listing, len(listingIDs))
	unique := uniqueString(listingIDs)
	if len(unique) == 0 {
		return byID, nil
	}
	var found []models.Listing
	if err := db.Select("listing_id", "active").Where("listing_id IN ?", unique).Find(&found).Error; err != nil {
		return nil, err
	}
	for _, listing := range found {
		byID[listing.ListingID] = listing
	}
	return byID, nil
}

// usersByStellarAddress loads the users for addresses in one query,
// selecting only the fields the notification path reads. Addresses
// with no matching user are simply absent from the result, matching
// the previous per-address lookup that skipped unknown participants.
func usersByStellarAddress(db *gorm.DB, addresses []string) ([]models.User, error) {
	unique := uniqueString(addresses)
	if len(unique) == 0 {
		return nil, nil
	}
	var users []models.User
	if err := db.Select("stellar_address", "email", "username").
		Where("stellar_address IN ?", unique).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func uniqueUint(values []uint) []uint {
	seen := make(map[uint]struct{}, len(values))
	unique := make([]uint, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	return unique
}

func uniqueString(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	unique := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	return unique
}

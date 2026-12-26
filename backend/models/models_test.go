package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openModelTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&User{}, &Asset{}, &Listing{}, &Transaction{}, &RecoveryCode{}))
	return db
}

func TestUserAndAssetDefaults(t *testing.T) {
	db := openModelTestDB(t)

	user := User{
		StellarAddress: "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF",
		Email:          "model@example.com",
		Username:       "modeluser",
		PasswordHash:   "hashed",
	}
	require.NoError(t, db.Create(&user).Error)
	assert.Equal(t, RoleUser, user.Role)
	assert.False(t, user.KYCVerified)

	asset := Asset{
		Name:         "Art Piece",
		Symbol:       "ART1",
		AssetType:    "art",
		TotalSupply:  100,
		ContractID:   "CAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAD2KM",
		OwnerAddress: user.StellarAddress,
	}
	require.NoError(t, db.Create(&asset).Error)
	assert.False(t, asset.Verified)

	listing := Listing{
		AssetID:      asset.ID,
		SellerAddr:   user.StellarAddress,
		Amount:       10,
		PricePerUnit: 500,
		ListingID:    "listing-1",
	}
	require.NoError(t, db.Create(&listing).Error)
	assert.True(t, listing.Active)

	tx := Transaction{
		AssetID:     asset.ID,
		FromAddress: user.StellarAddress,
		ToAddress:   "GBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBD",
		Amount:      5,
		TxHash:      "tx-1",
	}
	require.NoError(t, db.Create(&tx).Error)
	assert.Equal(t, "pending", tx.Status)
}

func TestRecoveryCodeTableName(t *testing.T) {
	assert.Equal(t, "user_recovery_codes", (RecoveryCode{}).TableName())
}

package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/parkerwinner/kor-AssetForge/testutil"
)

func TestTransferValidator_ValidateTransfer(t *testing.T) {
	db := testutil.NewTestDB(t, &models.User{}, &models.KYCRecord{}, &models.Asset{})

	sender := models.User{
		StellarAddress: "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF",
		Email:          "sender@example.com",
		Username:       "sender",
		PasswordHash:   "hash",
		KYCVerified:    true,
	}
	recipient := models.User{
		StellarAddress: "GBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBD",
		Email:          "recipient@example.com",
		Username:       "recipient",
		PasswordHash:   "hash",
		KYCVerified:    true,
	}
	unverified := models.User{
		StellarAddress: "GCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC",
		Email:          "unverified@example.com",
		Username:       "unverified",
		PasswordHash:   "hash",
		KYCVerified:    false,
	}
	require.NoError(t, db.Create(&sender).Error)
	require.NoError(t, db.Create(&recipient).Error)
	require.NoError(t, db.Create(&unverified).Error)

	asset := models.Asset{
		Name:         "Solar Bond",
		Symbol:       "SLR",
		AssetType:    "bond",
		TotalSupply:  1000,
		ContractID:   "CAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAD2KM",
		OwnerAddress: sender.StellarAddress,
	}
	require.NoError(t, db.Create(&asset).Error)

	v := NewTransferValidator(db)

	tests := []struct {
		name      string
		from      string
		to        string
		assetID   uint
		amount    int64
		wantErr   bool
		errSubstr string
	}{
		{"valid transfer", sender.StellarAddress, recipient.StellarAddress, asset.ID, 10, false, ""},
		{"non-positive amount", sender.StellarAddress, recipient.StellarAddress, asset.ID, 0, true, "amount must be positive"},
		{"unregistered sender", "GUNKNOWN", recipient.StellarAddress, asset.ID, 10, true, "not a registered platform user"},
		{"unverified recipient", sender.StellarAddress, unverified.StellarAddress, asset.ID, 10, true, "has not completed KYC"},
		{"missing asset", sender.StellarAddress, recipient.StellarAddress, 9999, 10, true, "failed to load asset"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := v.ValidateTransfer(tc.from, tc.to, tc.assetID, tc.amount)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.errSubstr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

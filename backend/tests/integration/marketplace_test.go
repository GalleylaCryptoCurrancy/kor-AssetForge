//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/parkerwinner/kor-AssetForge/models"
)

func TestMarketplaceListingAndRestrictions(t *testing.T) {
	env := NewIntegrationEnv(t)
	defer env.Cleanup()

	seller := SeedVerifiedUser(t, env.DB, "market_seller@example.com", "market_seller", 3)
	unverifiedAddr := "GDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD"

	asset := models.Asset{
		Name:         "Fine Art Fund",
		Symbol:       "FAF",
		AssetType:    "art",
		TotalSupply:  5000,
		ContractID:   "CAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAD2KM",
		OwnerAddress: seller.StellarAddress,
	}
	require.NoError(t, env.DB.Create(&asset).Error)

	// Valid marketplace listing succeeds
	wList := env.DoRequest(t, http.MethodPost, "/api/v1/marketplace/list", map[string]interface{}{
		"asset_id":       asset.ID,
		"seller_address": seller.StellarAddress,
		"amount":         50,
		"price_per_unit": 1000,
	}, "")
	require.Equal(t, http.StatusCreated, wList.Code, wList.Body.String())

	// Transfer to unregistered/unverified recipient is rejected
	wRestricted := env.DoRequest(t, http.MethodPost, "/api/v1/marketplace/transfer", map[string]interface{}{
		"asset_id":     asset.ID,
		"from_address": seller.StellarAddress,
		"to_address":   unverifiedAddr,
		"amount":       10,
	}, "")
	assert.Equal(t, http.StatusForbidden, wRestricted.Code, wRestricted.Body.String())

	// Transactions endpoint returns paginated response
	wTx := env.DoRequest(t, http.MethodGet, "/api/v1/transactions?page=1&limit=10", nil, "")
	require.Equal(t, http.StatusOK, wTx.Code, wTx.Body.String())
	var txResp map[string]interface{}
	require.NoError(t, json.Unmarshal(wTx.Body.Bytes(), &txResp))
}

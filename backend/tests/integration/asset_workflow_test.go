//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/parkerwinner/kor-AssetForge/models"
)

func TestAssetCreationToTransferWorkflow(t *testing.T) {
	env := NewIntegrationEnv(t)
	defer env.Cleanup()

	seller := SeedVerifiedUser(t, env.DB, "seller@example.com", "seller_user", 1)
	buyer := SeedVerifiedUser(t, env.DB, "buyer@example.com", "buyer_user", 2)

	// 1. Create / tokenize asset
	createPayload := map[string]interface{}{
		"issuer_account": seller.StellarAddress,
		"name":           "Manhattan Commercial Tower",
		"symbol":         "MCT1",
		"description":    "Tokenized commercial real estate",
		"asset_type":     "real_estate",
		"total_supply":   10000,
		"fractions":      100,
	}
	wCreate := env.DoRequest(t, http.MethodPost, "/api/v1/assets", createPayload, "")
	require.Equal(t, http.StatusCreated, wCreate.Code, wCreate.Body.String())

	var created models.Asset
	require.NoError(t, json.Unmarshal(wCreate.Body.Bytes(), &created))
	require.NotZero(t, created.ID)
	assert.Equal(t, "MCT1", created.Symbol)

	// 2. Retrieve asset by ID
	wGet := env.DoRequest(t, http.MethodGet, fmt.Sprintf("/api/v1/assets/%d", created.ID), nil, "")
	require.Equal(t, http.StatusOK, wGet.Code, wGet.Body.String())

	// 3. List asset on marketplace
	listPayload := map[string]interface{}{
		"asset_id":       created.ID,
		"seller_address": seller.StellarAddress,
		"amount":         100,
		"price_per_unit": 2500,
	}
	wList := env.DoRequest(t, http.MethodPost, "/api/v1/marketplace/list", listPayload, "")
	require.Equal(t, http.StatusCreated, wList.Code, wList.Body.String())

	// 4. Transfer asset to verified buyer
	transferPayload := map[string]interface{}{
		"asset_id":     created.ID,
		"from_address": seller.StellarAddress,
		"to_address":   buyer.StellarAddress,
		"amount":       25,
		"memo":         "Initial allocation",
	}
	wTransfer := env.DoRequest(t, http.MethodPost, "/api/v1/marketplace/transfer", transferPayload, "")
	require.Equal(t, http.StatusOK, wTransfer.Code, wTransfer.Body.String())

	// 5. Verify transaction persisted in PostgreSQL
	var txCount int64
	require.NoError(t, env.DB.Model(&models.Transaction{}).Where("asset_id = ?", created.ID).Count(&txCount).Error)
	assert.GreaterOrEqual(t, txCount, int64(1))
}

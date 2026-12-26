package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/parkerwinner/kor-AssetForge/validator"
	"github.com/stellar/go/strkey"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type recordingIndexer struct {
	indexed chan models.Asset
	err     error
}

func newRecordingIndexer(err error) *recordingIndexer {
	return &recordingIndexer{indexed: make(chan models.Asset, 4), err: err}
}

func (r *recordingIndexer) IndexAsset(_ context.Context, asset *models.Asset) error {
	r.indexed <- *asset
	return r.err
}

func (r *recordingIndexer) next(t *testing.T) models.Asset {
	t.Helper()
	select {
	case a := <-r.indexed:
		return a
	case <-time.After(2 * time.Second):
		t.Fatal("asset was not indexed")
		return models.Asset{}
	}
}

func (r *recordingIndexer) none(t *testing.T) {
	t.Helper()
	select {
	case a := <-r.indexed:
		t.Fatalf("unexpected index call for asset %d", a.ID)
	case <-time.After(100 * time.Millisecond):
	}
}

type failingInvoker struct{}

func (failingInvoker) InvokeContract(string, string, []interface{}) (string, error) {
	return "", errors.New("soroban down")
}

func newIndexedAssetHandler(t *testing.T, invoker contractInvoker, index assetIndexer) (*AssetHandler, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	require.NoError(t, validator.Init())
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&models.Asset{}, &models.FractionalizationConfig{}))
	contractID := strkey.MustEncode(strkey.VersionByteContract, bytes.Repeat([]byte{42}, 32))
	h, err := NewAssetHandler(db, invoker, nil, nil, contractID)
	require.NoError(t, err)
	if index != nil {
		h.SetSearchIndex(index)
	}
	return h, db
}

func postJSON(t *testing.T, handler gin.HandlerFunc, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	router := gin.New()
	router.POST("/x", handler)
	payload, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func tokenizePayload() validator.TokenizeAssetRequest {
	return validator.TokenizeAssetRequest{
		IssuerAccount: strkey.MustEncode(strkey.VersionByteAccountID, make([]byte, 32)),
		Name:          "Harbour Tower", Symbol: "HBT", AssetType: "real_estate", TotalSupply: 1000,
	}
}

func TestTokenizeAssetIndexesCreatedAsset(t *testing.T) {
	index := newRecordingIndexer(nil)
	h, _ := newIndexedAssetHandler(t, &recordingContractInvoker{}, index)

	w := postJSON(t, h.TokenizeAsset, tokenizePayload())

	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	got := index.next(t)
	require.NotZero(t, got.ID)
	require.Equal(t, "Harbour Tower", got.Name)
	require.Equal(t, "HBT", got.Symbol)
	require.Equal(t, tokenizePayload().IssuerAccount, got.OwnerAddress)
	require.True(t, got.Verified)
}

func TestTokenizeAssetIndexesWhenContractFails(t *testing.T) {
	index := newRecordingIndexer(nil)
	h, _ := newIndexedAssetHandler(t, failingInvoker{}, index)

	w := postJSON(t, h.TokenizeAsset, tokenizePayload())

	require.Equal(t, http.StatusAccepted, w.Code, w.Body.String())
	require.False(t, index.next(t).Verified)
}

func TestTokenizeAssetSucceedsWhenIndexingFails(t *testing.T) {
	index := newRecordingIndexer(errors.New("es unavailable"))
	h, db := newIndexedAssetHandler(t, &recordingContractInvoker{}, index)

	w := postJSON(t, h.TokenizeAsset, tokenizePayload())

	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	index.next(t)
	var count int64
	require.NoError(t, db.Model(&models.Asset{}).Count(&count).Error)
	require.EqualValues(t, 1, count)
}

func TestTokenizeAssetWithoutIndexStillCreates(t *testing.T) {
	h, _ := newIndexedAssetHandler(t, &recordingContractInvoker{}, nil)
	w := postJSON(t, h.TokenizeAsset, tokenizePayload())
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
}

func TestTokenizeAssetInvalidPayloadIsNotIndexed(t *testing.T) {
	index := newRecordingIndexer(nil)
	h, _ := newIndexedAssetHandler(t, &recordingContractInvoker{}, index)
	bad := tokenizePayload()
	bad.IssuerAccount = "INVALID"

	w := postJSON(t, h.TokenizeAsset, bad)

	require.Equal(t, http.StatusBadRequest, w.Code)
	index.none(t)
}

func TestMakeMetadataImmutableReindexesAsset(t *testing.T) {
	index := newRecordingIndexer(nil)
	h, db := newIndexedAssetHandler(t, &recordingContractInvoker{}, index)
	asset := models.Asset{Name: "Vineyard", Symbol: "VIN", AssetType: "land", TotalSupply: 10, MetadataURI: "ipfs://meta"}
	require.NoError(t, db.Create(&asset).Error)

	w := postJSON(t, h.MakeMetadataImmutable, validator.MakeImmutableRequest{AssetID: asset.ID})

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	got := index.next(t)
	require.Equal(t, asset.ID, got.ID)
	require.True(t, got.IsImmutable)
}

func TestMakeMetadataImmutableMissingAssetIsNotIndexed(t *testing.T) {
	index := newRecordingIndexer(nil)
	h, _ := newIndexedAssetHandler(t, &recordingContractInvoker{}, index)

	w := postJSON(t, h.MakeMetadataImmutable, validator.MakeImmutableRequest{AssetID: 999})

	require.Equal(t, http.StatusNotFound, w.Code)
	index.none(t)
}

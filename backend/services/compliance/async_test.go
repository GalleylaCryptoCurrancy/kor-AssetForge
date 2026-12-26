package compliance

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/parkerwinner/kor-AssetForge/services"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type stubAML struct {
	result *services.AMLResult
	err    error
	calls  int
}

func (s *stubAML) Screen(fullName, nationality, dob string) (*services.AMLResult, error) {
	s.calls++
	return s.result, s.err
}

func (s *stubAML) Lists() []string { return []string{"OFAC"} }

func amlFixture(t *testing.T, provider services.AMLScreeningProvider) (*AMLScreener, *gorm.DB, models.KYCRecord) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&models.KYCRecord{}, &models.AMLScreening{}, &models.ComplianceAuditLog{}))
	kyc := models.KYCRecord{UserID: 9, FullName: "Ada Obi", Nationality: "NG", DateOfBirth: "1990-01-01", Status: models.KYCStatus("pending")}
	require.NoError(t, db.Create(&kyc).Error)
	return &AMLScreener{DB: db, Provider: provider}, db, kyc
}

func reload(t *testing.T, db *gorm.DB, id uint) models.KYCRecord {
	t.Helper()
	var k models.KYCRecord
	require.NoError(t, db.First(&k, id).Error)
	return k
}

func auditActions(t *testing.T, db *gorm.DB) []string {
	t.Helper()
	var actions []string
	require.NoError(t, db.Model(&models.ComplianceAuditLog{}).Order("id").Pluck("action", &actions).Error)
	return actions
}

func TestScreenByIDClearMarksAMLCleared(t *testing.T) {
	provider := &stubAML{result: &services.AMLResult{ScreeningID: "s1", Status: "clear", RiskLevel: "low", ScreenedAt: time.Now()}}
	s, db, kyc := amlFixture(t, provider)

	screening, err := s.ScreenByID(context.Background(), kyc.ID, "10.0.0.1")

	require.NoError(t, err)
	require.Equal(t, "clear", screening.Status)
	require.Equal(t, kyc.ID, screening.KYCRecordID)
	got := reload(t, db, kyc.ID)
	require.True(t, got.AMLCleared)
	require.Equal(t, models.KYCStatus("pending"), got.Status)
	require.Equal(t, []string{"aml_screened"}, auditActions(t, db))
	var ip string
	require.NoError(t, db.Model(&models.ComplianceAuditLog{}).Pluck("ip_address", &ip).Error)
	require.Equal(t, "10.0.0.1", ip)
}

func TestScreenByIDFlaggedRoutesToReview(t *testing.T) {
	provider := &stubAML{result: &services.AMLResult{ScreeningID: "s2", Status: "flagged", RiskLevel: "high", Matches: []string{"OFAC"}, ScreenedAt: time.Now()}}
	s, db, kyc := amlFixture(t, provider)

	_, err := s.ScreenByID(context.Background(), kyc.ID, "")

	require.NoError(t, err)
	got := reload(t, db, kyc.ID)
	require.False(t, got.AMLCleared)
	require.Equal(t, models.KYCStatusReview, got.Status)
}

func TestScreenByIDProviderErrorRoutesToReview(t *testing.T) {
	provider := &stubAML{err: errors.New("provider timeout")}
	s, db, kyc := amlFixture(t, provider)

	_, err := s.ScreenByID(context.Background(), kyc.ID, "")

	require.EqualError(t, err, "provider timeout")
	require.Equal(t, models.KYCStatusReview, reload(t, db, kyc.ID).Status)
	require.Equal(t, []string{"aml_screening_error"}, auditActions(t, db))
	var count int64
	require.NoError(t, db.Model(&models.AMLScreening{}).Count(&count).Error)
	require.Zero(t, count)
}

func TestScreenByIDMissingRecord(t *testing.T) {
	provider := &stubAML{}
	s, _, _ := amlFixture(t, provider)

	_, err := s.ScreenByID(context.Background(), 404, "")

	require.ErrorIs(t, err, ErrKYCRecordNotFound)
	require.Zero(t, provider.calls)
}

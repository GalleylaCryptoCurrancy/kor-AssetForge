package compliance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/parkerwinner/kor-AssetForge/services"
	"gorm.io/gorm"
)

// ErrKYCRecordNotFound means the record to screen no longer exists, so a
// background screening job should not be retried.
var ErrKYCRecordNotFound = errors.New("kyc record not found")

// AMLScreener screens a stored KYC record against the configured AML provider.
// It is shared by the synchronous screening endpoint and the background
// compliance:aml_screen job.
type AMLScreener struct {
	DB       *gorm.DB
	Provider services.AMLScreeningProvider
}

// ScreenByID loads the KYC record and screens it.
func (s *AMLScreener) ScreenByID(ctx context.Context, kycID uint, clientIP string) (*models.AMLScreening, error) {
	var kyc models.KYCRecord
	if err := s.DB.WithContext(ctx).First(&kyc, kycID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: %d", ErrKYCRecordNotFound, kycID)
		}
		return nil, err
	}
	return s.Screen(&kyc, clientIP)
}

// Screen persists the provider result and updates the KYC record: a provider
// error or a flagged result both route the record to manual review rather
// than letting it proceed toward approval.
func (s *AMLScreener) Screen(kyc *models.KYCRecord, clientIP string) (*models.AMLScreening, error) {
	result, err := s.Provider.Screen(kyc.FullName, kyc.Nationality, kyc.DateOfBirth)
	if err != nil {
		s.DB.Model(kyc).Update("status", models.KYCStatusReview)
		s.audit(kyc.UserID, "aml_screening_error", "KYCRecord", kyc.ID,
			map[string]interface{}{"error": err.Error()}, clientIP)
		return nil, err
	}

	matchesJSON, _ := json.Marshal(result.Matches)
	now := result.ScreenedAt
	screening := models.AMLScreening{
		KYCRecordID: kyc.ID,
		ScreeningID: result.ScreeningID,
		Status:      result.Status,
		RiskLevel:   models.AMLRiskLevel(result.RiskLevel),
		Matches:     string(matchesJSON),
		ScreenedAt:  &now,
	}
	if err := s.DB.Create(&screening).Error; err != nil {
		return nil, fmt.Errorf("failed to save AML screening: %w", err)
	}

	switch result.Status {
	case "clear":
		s.DB.Model(kyc).Update("aml_cleared", true)
	case "flagged":
		// Flagged never auto-clears or auto-rejects -- it waits for a human
		// decision via ResolveAMLReview.
		s.DB.Model(kyc).Updates(map[string]interface{}{"aml_cleared": false, "status": models.KYCStatusReview})
	}

	s.audit(kyc.UserID, "aml_screened", "AMLScreening", screening.ID,
		map[string]interface{}{"status": result.Status, "risk_level": result.RiskLevel}, clientIP)

	return &screening, nil
}

func (s *AMLScreener) audit(userID uint, action, entityType string, entityID uint, details map[string]interface{}, ip string) {
	raw, _ := json.Marshal(details)
	entry := models.ComplianceAuditLog{
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    string(raw),
		IPAddress:  ip,
	}
	if err := s.DB.Create(&entry).Error; err != nil {
		log.Printf("compliance: failed to write audit log: %v", err)
	}
}

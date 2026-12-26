package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/parkerwinner/kor-AssetForge/testutil"
)

func TestNotificationService_Notify(t *testing.T) {
	db := testutil.NewTestDB(t, &models.User{}, &models.Notification{}, &models.NotificationPreference{})
	user := models.User{
		StellarAddress: "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF",
		Email:          "notify@example.com",
		Username:       "notifyuser",
		PasswordHash:   "hash",
	}
	require.NoError(t, db.Create(&user).Error)

	emailMock := &testutil.MockEmailService{}
	svc := NewNotificationService(db, emailMock)

	svc.Notify(user.ID, models.NotificationType("system"), "Asset Verified", "Your asset is live.", nil, "asset")

	var stored []models.Notification
	require.NoError(t, db.Where("user_id = ?", user.ID).Find(&stored).Error)
	require.Len(t, stored, 1)
	assert.Equal(t, "Asset Verified", stored[0].Title)

	// Opt out of in-app notifications for this type
	require.NoError(t, db.Create(&models.NotificationPreference{
		UserID:           user.ID,
		NotificationType: models.NotificationType("marketing"),
		InApp:            false,
		Email:            false,
		Push:             false,
	}).Error)

	svc.Notify(user.ID, models.NotificationType("marketing"), "Promo", "Skipped", nil, "")
	require.NoError(t, db.Where("user_id = ?", user.ID).Find(&stored).Error)
	assert.Len(t, stored, 1)
}

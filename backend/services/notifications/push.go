// Package notifications stores device push tokens and the server-side hook
// for sending push notifications (#485).
//
// This does not call Firebase Cloud Messaging or APNs: provisioning real
// Firebase/Apple credentials, and adding the native react-native-push-notification
// dependency with no device to test it on, are out of scope for this change.
// Send returns an error so callers never believe a notification went out.
package notifications

import (
	"errors"

	"github.com/parkerwinner/kor-AssetForge/models"
	"gorm.io/gorm"
)

// ErrPushNotConfigured is returned by Send until a real FCM/APNs client is wired in.
var ErrPushNotConfigured = errors.New("push notifications: no FCM/APNs client configured")

// PushService stores device tokens and will dispatch push notifications once
// a real provider client is wired in.
type PushService struct {
	db *gorm.DB
}

// NewPushService constructs a PushService.
func NewPushService(db *gorm.DB) *PushService {
	return &PushService{db: db}
}

// RegisterDevice upserts a device token for a user.
func (s *PushService) RegisterDevice(userID uint, token, platform string) error {
	if token == "" || (platform != "ios" && platform != "android") {
		return errors.New("push notifications: invalid token or platform")
	}
	dt := models.DeviceToken{UserID: userID, Token: token, Platform: platform}
	return s.db.Where("token = ?", token).
		Assign(models.DeviceToken{UserID: userID, Platform: platform}).
		FirstOrCreate(&dt).Error
}

// UnregisterDevice removes a device token, e.g. when the user disables
// notifications in app settings.
func (s *PushService) UnregisterDevice(token string) error {
	return s.db.Where("token = ?", token).Delete(&models.DeviceToken{}).Error
}

// Send looks up a user's device tokens and would dispatch title/body to each
// via FCM/APNs. The provider call isn't wired up, so this always returns
// ErrPushNotConfigured - callers should treat push as best-effort and not
// fail the triggering action (asset transfer, listing sold, etc.) on this error.
func (s *PushService) Send(userID uint, title, body string) error {
	var tokens []models.DeviceToken
	if err := s.db.Where("user_id = ?", userID).Find(&tokens).Error; err != nil {
		return err
	}
	if len(tokens) == 0 {
		return nil
	}
	return ErrPushNotConfigured
}

package eventstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/parkerwinner/kor-AssetForge/models"
	"gorm.io/gorm"
)

var ErrUnsupportedEvent = errors.New("unsupported asset event type or version")

type Store struct{ db *gorm.DB }

func New(db *gorm.DB) *Store { return &Store{db: db} }

func (s *Store) Append(ctx context.Context, assetID uint, eventType models.AssetEventType, payload any, actorUserID *uint, correlationID string) (models.AssetEvent, error) {
	if err := s.db.WithContext(ctx).AutoMigrate(&models.AssetEvent{}); err != nil {
		return models.AssetEvent{}, err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return models.AssetEvent{}, err
	}
	event := models.AssetEvent{
		EventID: uuid.NewString(), AssetID: assetID, EventType: eventType,
		EventVersion: 1, Payload: string(raw), ActorUserID: actorUserID,
		CorrelationID: correlationID,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var last models.AssetEvent
		if err := tx.Where("asset_id = ?", assetID).Order("sequence DESC").First(&last).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		event.Sequence = last.Sequence + 1
		event.OccurredAt = event.OccurredAt.UTC()
		if event.OccurredAt.IsZero() {
			event.OccurredAt = event.CreatedAt
		}
		if event.OccurredAt.IsZero() {
			event.OccurredAt = time.Now().UTC()
		}
		event.CreatedAt = event.OccurredAt
		return tx.Create(&event).Error
	})
	return event, err
}

func (s *Store) History(ctx context.Context, assetID uint, limit, offset int) ([]models.AssetEvent, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	var events []models.AssetEvent
	err := s.db.WithContext(ctx).Where("asset_id = ?", assetID).Order("sequence ASC").Limit(limit).Offset(offset).Find(&events).Error
	return events, err
}

func (s *Store) Validate(event models.AssetEvent) error {
	if event.EventVersion != 1 {
		return fmt.Errorf("%w: version %d", ErrUnsupportedEvent, event.EventVersion)
	}
	switch event.EventType {
	case models.AssetCreated, models.OwnershipTransferred, models.PriceUpdated, models.MetadataUpdated:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrUnsupportedEvent, event.EventType)
	}
}

package models

import "time"

// AssetEventType identifies a versioned asset-domain event.
type AssetEventType string

const (
	AssetCreated         AssetEventType = "AssetCreated"
	OwnershipTransferred AssetEventType = "OwnershipTransferred"
	PriceUpdated         AssetEventType = "PriceUpdated"
	MetadataUpdated      AssetEventType = "MetadataUpdated"
)

// AssetEvent is an immutable append-only record in the asset event log.
type AssetEvent struct {
	ID            uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	EventID       string         `gorm:"type:varchar(36);uniqueIndex;not null" json:"event_id"`
	AssetID       uint           `gorm:"not null;index:idx_asset_events_asset_sequence,priority:1" json:"asset_id"`
	EventType     AssetEventType `gorm:"type:varchar(64);not null;index" json:"event_type"`
	EventVersion  int            `gorm:"not null" json:"event_version"`
	Payload       string         `gorm:"type:text;not null" json:"payload"`
	ActorUserID   *uint          `gorm:"index" json:"actor_user_id,omitempty"`
	CorrelationID string         `gorm:"type:varchar(36);index" json:"correlation_id,omitempty"`
	Sequence      uint64         `gorm:"not null;index:idx_asset_events_asset_sequence,priority:2" json:"sequence"`
	OccurredAt    time.Time      `gorm:"not null;index" json:"occurred_at"`
	CreatedAt     time.Time      `gorm:"not null" json:"-"`
}

func (AssetEvent) TableName() string { return "asset_events" }

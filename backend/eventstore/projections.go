package eventstore

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/parkerwinner/kor-AssetForge/models"
)

type AssetProjection struct {
	AssetID      uint
	Name         string
	Symbol       string
	Description  string
	AssetType    string
	OwnerAddress string
	TotalSupply  int64
	Metadata     map[string]any
	PricePerUnit int64
}

func (s *Store) Rebuild(ctx context.Context, assetID uint) (AssetProjection, error) {
	events, err := s.History(ctx, assetID, 1000, 0)
	if err != nil {
		return AssetProjection{}, err
	}
	project := AssetProjection{AssetID: assetID, Metadata: map[string]any{}}
	var previous uint64
	for _, event := range events {
		if err := s.Validate(event); err != nil {
			return AssetProjection{}, err
		}
		if previous != 0 && event.Sequence != previous+1 {
			return AssetProjection{}, fmt.Errorf("invalid asset event sequence: got %d after %d", event.Sequence, previous)
		}
		previous = event.Sequence

		var payload map[string]any
		if err := json.Unmarshal([]byte(event.Payload), &payload); err != nil {
			return AssetProjection{}, err
		}
		switch event.EventType {
		case models.AssetCreated:
			project.Name, _ = payload["name"].(string)
			project.Symbol, _ = payload["symbol"].(string)
			project.Description, _ = payload["description"].(string)
			project.AssetType, _ = payload["asset_type"].(string)
			project.OwnerAddress, _ = payload["owner_address"].(string)
			if v, ok := payload["total_supply"].(float64); ok {
				project.TotalSupply = int64(v)
			}
		case models.OwnershipTransferred:
			project.OwnerAddress, _ = payload["to_address"].(string)
		case models.PriceUpdated:
			if v, ok := payload["price_per_unit"].(float64); ok {
				project.PricePerUnit = int64(v)
			}
		case models.MetadataUpdated:
			if metadata, ok := payload["metadata"].(map[string]any); ok {
				project.Metadata = metadata
			}
		}
	}
	return project, nil
}

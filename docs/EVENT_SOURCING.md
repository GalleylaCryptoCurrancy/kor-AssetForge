# Asset Event Sourcing

Asset state changes are recorded in the immutable `asset_events` table. Supported event types are `AssetCreated`, `OwnershipTransferred`, `PriceUpdated`, and `MetadataUpdated`. Every event includes a unique event ID, asset ID, event version, sequence, actor, correlation ID, timestamp, and JSON payload.

The event store appends events in database transactions together with the current asset/listing state change. The sequence is unique per asset, and event version 1 is the only supported version today. Unknown types or unsupported versions are rejected.

`eventstore.Rebuild` deterministically replayes a bounded asset history in sequence order to reconstruct the projection. Normal reads use the existing asset/listing tables as materialized current state; the event table remains the authoritative audit history.

REST and GraphQL mutations that change assets append events through the event store. WebSocket notifications are emitted only after the database transaction commits. Future event types or payload changes must add a new explicit version and decoder branch; historical payloads must not be rewritten.

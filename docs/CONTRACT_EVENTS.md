# Contract Events

Event names use snake_case and the first topic is the event name. Consumers should
filter by topic and asset/listing identifiers rather than parsing transaction
payloads.

| Event | Indexed topics | Payload | State change |
| --- | --- | --- | --- |
| `asset_created` | owner | asset id, name, symbol, initial supply | Asset initialized |
| `mint` | recipient | amount | Supply minted |
| `transfer` | from, to | amount | Ownership balance changed |
| `listing_created` | listing id, asset id | seller, amount, price | Listing created |
| `listing_sold` | listing id, asset id | buyer, amount | Listing purchase |
| `listing_cancelled` | listing id, asset id | seller | Listing cancelled |
| `whitelist_added` / `whitelist_removed` | caller | account | Whitelist changed |
| `blacklist_added` / `blacklist_removed` | caller | account | Blacklist changed |
| `account_frozen` / `account_unfrozen` | caller | account | Account freeze changed |

Compliance events should be consumed at-least-once; handlers must remain
idempotent because RPC polling can overlap.

## Backend listener

`backend/services/stellar/event_listener.go` polls the configured Soroban RPC
`/events` endpoint and dispatches decoded events to registered handlers. Configure
the listener with `SOROBAN_RPC_URL`, `SOROBAN_EVENT_START_CURSOR`, and
`SOROBAN_EVENT_POLL_INTERVAL`. The listener is additive and does not replace
transaction/contract-state reconciliation.

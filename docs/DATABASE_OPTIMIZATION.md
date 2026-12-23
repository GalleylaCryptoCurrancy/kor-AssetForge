# Database query patterns (N+1 avoidance)

Issue #532 audited the asset/marketplace handlers for N+1 query
patterns: one query for a list, then one extra query per row to load
related data. This document records what was found, what changed, and
the pattern to follow so it does not come back.

## What the audit found

- `Asset` has no owner relation to preload: the owner is stored as a
  plain `owner_address` string, so `ListAssets` already issues a
  single paginated query and there is nothing to `Preload` there.
- `ListTransactions` returned transactions with an empty `asset`
  object, leaving every client to resolve `asset_id` row by row.
- `ExecuteBatch` issued one `SELECT` per operation: one asset lookup
  per `transfer` operation and one listing lookup per
  `cancel_listing` operation, inside the batch loop.
- `notifyTransactionParticipants` issued one user `SELECT` per
  participant address.

There is no `backend/handlers/marketplace.go`,
`backend/database/queries.go`, or `backend/middleware/query_logger.go`
in this codebase; the marketplace surface lives in
`backend/handlers/assets.go`, so the fix landed there plus a small
helper file next to it.

## What changed

- `ListTransactions` now uses `Preload("Asset")`: GORM loads the whole
  page's assets in one batched `WHERE id IN (...)` query.
- `ExecuteBatch` resolves all transfer asset ids and cancel listing
  ids before the loop with two batched queries total
  (`existingAssetIDs`, `listingsByListingID` in
  `backend/handlers/assets_queries.go`), selecting only the columns
  the loop reads (`id`; `listing_id`, `active`). Results, error
  messages, and `previous_active` semantics are unchanged, including
  for duplicate operations against the same row.
- `notifyTransactionParticipants` loads both participants with one
  `WHERE stellar_address IN (...)` query selecting only
  `stellar_address`, `email`, and `username`
  (`usersByStellarAddress`). Unknown addresses are skipped as before.

## Measured query counts

`backend/handlers/assets_queries_test.go` counts executed SQL with a
GORM logger and asserts the counts, so regressions fail CI:

| Path | Before | After |
| --- | --- | --- |
| 25 transfer ops in one batch | 25 asset SELECTs | 1 |
| 25 cancel_listing ops in one batch | 25 listing SELECTs | 1 |
| Transaction page of 25 with assets | 27 (count + page + 25 lookups) | 3 (count + page + 1 preload) |
| Notify 2 participants | 2 user SELECTs | 1 |

## Pattern for new code

1. Never query inside a loop over request input or list rows. Collect
   the keys first, then load them with one `WHERE key IN ?` query (or
   `Preload` for a declared relation) and index the result in a map.
2. `Select` only the columns the caller reads, especially on `User`.
3. De-duplicate keys and skip the query entirely for an empty set.
4. Add a query-count assertion next to the handler test when a list
   endpoint gains related data.

To spot slow queries in a running deployment, enable GORM's logger
with a slow threshold on the database handle
(`logger.New(..., logger.Config{SlowThreshold: 200 * time.Millisecond})`)
rather than adding per-handler logging middleware.

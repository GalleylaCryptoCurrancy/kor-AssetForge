# Database Optimization & Indexing Strategy

Indexing strategy for **kor-AssetForge** PostgreSQL, covering the audit and
composite indexes added for issue #476. Related documents:

- [`DATABASE_SCHEMA.md`](./DATABASE_SCHEMA.md) — schema and foreign-key
  index inventory (migration `0040_add_missing_indexes`, #308)
- [`DATABASE_TUNING.md`](./DATABASE_TUNING.md) — connection-pool tuning
- [`MIGRATIONS.md`](./MIGRATIONS.md) — how migrations are run
- [`../scripts/analyze_indexes.sh`](../scripts/analyze_indexes.sh) —
  foreign-key index coverage check
- [`../scripts/analyze_slow_queries.sh`](../scripts/analyze_slow_queries.sh) —
  slow-query / sequential-scan / unused-index analysis (read-only)

The schema source of truth is `backend/migrations/sql/*.up.sql`
(embedded by `backend/migrations/migrator.go` and applied with
golang-migrate). There is intentionally no separate `schema.sql` copy:
a duplicated schema file drifts from the migrations that actually run.

## 1. Audit result (#476)

Static audit of every `*.up.sql` migration through `0042`:

| Measure | Count |
| --- | --- |
| Tables created | 89 |
| Foreign-key columns | 113 |
| Indexes before this change | 246 |
| Foreign-key columns without a leading-column index/unique | **0** |
| Composite indexes added by `0043_add_composite_indexes` | 25 |

Migration `0040` (#308) already closed the foreign-key gaps, so #476's
remaining work was composite coverage: the backend repeatedly filters by
an equality column (`user_id`, `asset_id`, `status`, `active`) and sorts
by `created_at DESC` (28 non-test `Order("created_at ...")` call sites). With only
single-column indexes, PostgreSQL must filter and then sort, or scan a
`created_at` index and discard non-matching rows. Migration `0043` adds
one composite per observed query shape, e.g.:

| Query shape (source) | Index |
| --- | --- |
| `WHERE user_id = ? ORDER BY created_at DESC` (`handlers/notifications.go`) | `idx_notifications_user_created_at (user_id, created_at DESC)` |
| `WHERE asset_id = ? ORDER BY created_at desc` (`handlers/assets.go`) | `idx_transactions_asset_created_at (asset_id, created_at DESC)` |
| `WHERE user_id = ? ORDER BY created_at desc` (`services/payment_gateway.go`) | `idx_payments_user_created_at (user_id, created_at DESC)` |
| `WHERE subscription_id = ? ORDER BY created_at DESC` (`handlers/outgoing_webhooks.go`) | `idx_webhook_delivery_logs_subscription_created_at (subscription_id, created_at DESC)` |
| `WHERE referrer_id = ? [AND status = ?] ORDER BY created_at DESC` (`services/referral_service.go`) | `idx_referrals_referrer_status_created_at (referrer_id, status, created_at DESC)` |
| Status review queues, newest first (disputes, KYC, approvals, indexed events, multi-sig proposals) | `idx_<table>_status_created_at (status, created_at DESC)` |
| Active marketplace listings, newest first | `idx_listings_active_created_at (active, created_at DESC)`, `idx_listings_asset_active_created_at (asset_id, active, created_at DESC)` |

The full list, with a comment per index, is in
`backend/migrations/sql/0043_add_composite_indexes.up.sql`; the matching
`.down.sql` drops exactly those 25 indexes in reverse order.

## 2. Indexing rules

1. **Every foreign key gets a leading-column index.** PostgreSQL does not
   create these automatically; without one, joins and `ON DELETE`/`UPDATE`
   cascades sequentially scan the referencing table. Verify with
   `scripts/analyze_indexes.sh` (must report 0 unindexed foreign keys).
2. **Composite order: equality columns first, sort/range column last.**
   `(user_id, status, created_at DESC)` serves `user_id = ?`,
   `user_id = ? AND status = ?`, and both plus `ORDER BY created_at DESC`.
   A composite also covers its leading-column-only queries, so do not add
   a redundant single-column index on the same leading column.
3. **Match the sort direction** (`created_at DESC`) so `ORDER BY ... DESC
   LIMIT n` reads the index in order with no sort node.
4. **Do not index everything.** Each index costs write throughput and
   disk. Add an index for an observed query shape (handler/service code,
   slow-query log, or `pg_stat_statements`), not for every column that
   merely exists. Low-cardinality columns (`status`, `active`) are only
   useful as the leading column of a composite that also carries the
   sort key, as in migration `0043`.
5. **Naming:** `idx_<table>_<columns...>` (unique: `uq_...`), per
   `DATABASE_SCHEMA.md`.
6. **New indexes go in a new numbered migration** with
   `CREATE INDEX IF NOT EXISTS` and a `.down.sql` that drops exactly what
   the `.up.sql` created. Never edit an already-applied migration.

## 3. Finding slow queries

Enable slow-query logging in staging (or with DBA approval in
production), then inspect:

```sql
ALTER SYSTEM SET log_min_duration_statement = '500ms';
SELECT pg_reload_conf();
```

For aggregated statistics, enable `pg_stat_statements`
(`shared_preload_libraries` + `CREATE EXTENSION pg_stat_statements;`).

Then run the read-only analyzer (safe on staging; it only reads
`pg_stat_*` views and runs `EXPLAIN` without `ANALYZE` on fixed sample
queries):

```bash
DATABASE_URL=postgresql://user:pass@host:5432/assetforge?sslmode=require \
  ./scripts/analyze_slow_queries.sh
```

It reports: slow-query logging settings, top statements by total time,
tables with the most sequential scans, never-scanned indexes, and sample
plans for the migration-`0043` query shapes.

## 4. Verifying an index helps (before/after)

On staging with representative data volume, for the query in question:

```sql
EXPLAIN ANALYZE
SELECT id, title, read, created_at
FROM notifications
WHERE user_id = 1
ORDER BY created_at DESC
LIMIT 50;
```

Expected after migration `0043`: an `Index Scan` (or `Index Only Scan`)
using `idx_notifications_user_created_at` with no `Sort` node and no
`Seq Scan` on `notifications`. Compare `Execution Time` and rows removed
by filter against the pre-migration plan. Note the planner may still
choose a sequential scan on tiny tables — that is correct behaviour, not
a missing index; verify on staging-sized data.

## 5. Production rollout note

Migration `0043` uses plain `CREATE INDEX` inside the golang-migrate
transaction, matching every prior index migration in this repository.
Plain creation takes a `SHARE` lock that blocks writes to the table while
the index builds. On a large production table, prefer building the same
indexes with `CREATE INDEX CONCURRENTLY` outside a transaction (which
golang-migrate cannot do inside a migration file), then apply the
migration — `IF NOT EXISTS` makes it a no-op for indexes already built.

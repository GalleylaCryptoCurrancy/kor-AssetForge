#!/usr/bin/env bash
# scripts/analyze_slow_queries.sh
# Read-only slow-query / index analysis for PostgreSQL (#476).
#
# Companion to scripts/analyze_indexes.sh (foreign-key coverage, #308).
# This script never writes: it only reads pg_stat_* views and runs EXPLAIN
# (without ANALYZE) on fixed sample queries, so it is safe on staging.
#
# Usage:
#   DATABASE_URL=postgresql://user:pass@host:5432/assetforge?sslmode=require \
#     ./scripts/analyze_slow_queries.sh
#
# To capture slow queries in the server log first (requires a reload;
# do this in staging, or with DBA approval in production):
#   ALTER SYSTEM SET log_min_duration_statement = '500ms';
#   SELECT pg_reload_conf();
# For aggregated statement stats, enable pg_stat_statements
# (shared_preload_libraries + CREATE EXTENSION pg_stat_statements).

set -euo pipefail

DB_URL="${DATABASE_URL:-postgresql://postgres:password@localhost:5432/assetforge?sslmode=disable}"

echo "========================================================"
echo "kor-AssetForge Slow Query Analyzer"
echo "========================================================"
echo "Target DB: ${DB_URL%%:*}://***@${DB_URL##*@}"
echo ""

if ! command -v psql >/dev/null 2>&1; then
    echo "Note: 'psql' client not installed on host. Run this script inside"
    echo "the PostgreSQL container or where psql is available."
    exit 0
fi

run_sql() {
    # $1 = heading, $2 = SQL. Failures are reported, never fatal: a missing
    # extension or view should not hide the remaining sections.
    echo "$1"
    echo "--------------------------------------------------------"
    if ! psql "$DB_URL" -v ON_ERROR_STOP=1 -c "$2"; then
        echo "Warning: query failed (see above); continuing."
    fi
    echo ""
}

run_sql "1. Slow-query logging configuration" "
    SELECT name, setting, unit
    FROM pg_settings
    WHERE name IN ('log_min_duration_statement', 'log_statement',
                   'shared_preload_libraries')
    ORDER BY name;
"

run_sql "2. Top 20 statements by total time (pg_stat_statements, if installed)" "
    SELECT calls,
           round(total_exec_time::numeric, 1) AS total_ms,
           round(mean_exec_time::numeric, 2)  AS mean_ms,
           rows,
           left(regexp_replace(query, '\\s+', ' ', 'g'), 120) AS query
    FROM pg_stat_statements
    ORDER BY total_exec_time DESC
    LIMIT 20;
"

run_sql "3. Tables with the most sequential scans (candidate missing indexes)" "
    SELECT relname AS table_name,
           seq_scan,
           seq_tup_read,
           idx_scan,
           n_live_tup AS live_rows
    FROM pg_stat_user_tables
    WHERE seq_scan > 0
    ORDER BY seq_tup_read DESC
    LIMIT 20;
"

run_sql "4. Indexes never scanned since stats reset (review before dropping)" "
    SELECT relname AS table_name,
           indexrelname AS index_name,
           pg_size_pretty(pg_relation_size(indexrelid)) AS index_size
    FROM pg_stat_user_indexes
    WHERE idx_scan = 0
    ORDER BY pg_relation_size(indexrelid) DESC
    LIMIT 20;
"

# Sample plans for the composite-index query shapes added in migration 0043.
# EXPLAIN without ANALYZE: the planner output only, no execution, no writes.
# On a populated database these should show Index Scan / Index Only Scan
# using the idx_*_created_at composites, not Seq Scan + Sort.
run_sql "5. Sample plan: active listings, newest first" "
    EXPLAIN SELECT id, asset_id, price_per_unit, created_at
    FROM listings
    WHERE active = TRUE
    ORDER BY created_at DESC
    LIMIT 20;
"

run_sql "6. Sample plan: notification feed for one user, newest first" "
    EXPLAIN SELECT id, title, read, created_at
    FROM notifications
    WHERE user_id = 1
    ORDER BY created_at DESC
    LIMIT 50;
"

run_sql "7. Sample plan: transactions for one asset, newest first" "
    EXPLAIN SELECT id, amount, status, created_at
    FROM transactions
    WHERE asset_id = 1
    ORDER BY created_at DESC
    LIMIT 20;
"

echo "========================================================"
echo "Analysis Complete"
echo "========================================================"
echo "Next steps: for any Seq Scan on a large table above, re-run with"
echo "EXPLAIN ANALYZE on staging, check docs/DATABASE_OPTIMIZATION.md,"
echo "and add the index in a new numbered migration (never edit an"
echo "already-applied migration)."

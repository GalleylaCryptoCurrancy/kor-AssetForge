#!/usr/bin/env bash
# scripts/analyze_slow_queries.sh
# Identifies slow queries, sequential scans on large tables, and runs EXPLAIN ANALYZE (#476).

set -euo pipefail

DB_URL="${DATABASE_URL:-postgresql://postgres:password@localhost:5432/assetforge?sslmode=disable}"
SLOW_MS="${SLOW_QUERY_MS:-100}"

echo "========================================================"
echo "kor-AssetForge PostgreSQL Slow Query & Scan Analyzer"
echo "========================================================"
echo "Target DB: ${DB_URL%%:*}://***@${DB_URL##*@}"
echo "Slow threshold: ${SLOW_MS}ms"
echo ""

if ! command -v psql >/dev/null 2>&1; then
    echo "Error: 'psql' client not found in PATH."
    exit 1
fi

echo "1. Tables with High Sequential Scan Counts:"
echo "--------------------------------------------------------"
psql "$DB_URL" -c "
SELECT
    relname AS table_name,
    seq_scan,
    seq_tup_read,
    idx_scan,
    n_live_tup AS estimated_rows
FROM pg_stat_user_tables
WHERE seq_scan > 0
ORDER BY seq_tup_read DESC
LIMIT 20;
" || true

echo ""
echo "2. Top Slow Queries (requires pg_stat_statements):"
echo "--------------------------------------------------------"
psql "$DB_URL" -c "
SELECT
    calls,
    round(mean_exec_time::numeric, 2) AS mean_ms,
    round(total_exec_time::numeric, 2) AS total_ms,
    rows,
    left(query, 100) AS query_preview
FROM pg_stat_statements
WHERE mean_exec_time > ${SLOW_MS}
ORDER BY mean_exec_time DESC
LIMIT 15;
" 2>/dev/null || echo "Note: pg_stat_statements extension not enabled."

echo ""
echo "3. EXPLAIN (ANALYZE, BUFFERS) on Common Queries:"
echo "--------------------------------------------------------"
psql "$DB_URL" -c "
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, asset_id, event_type, occurred_at
FROM asset_events
WHERE asset_id = 1
ORDER BY occurred_at DESC
LIMIT 20;
" || true

echo ""
echo "========================================================"
echo "Slow Query Analysis Complete"
echo "========================================================"

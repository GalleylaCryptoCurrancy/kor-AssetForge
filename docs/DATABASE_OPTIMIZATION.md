# Database Optimization & Indexing Strategy

## Overview

This document describes the PostgreSQL indexing strategy for `kor-AssetForge` to prevent full table scans on foreign key JOINs, multi-column `WHERE` filters, and `ORDER BY` timestamp queries.

## Indexing Principles

1. **Foreign Key Columns**: Every foreign key column is indexed to ensure $O(\log N)$ B-tree lookups during `JOIN`s and `ON DELETE` / `ON UPDATE` referential integrity checks.
2. **Composite Indexes**: Multi-column indexes follow the **Equality → Sort → Range** rule (e.g., `(asset_id, event_type, occurred_at DESC)` or `(user_id, created_at DESC)`), allowing PostgreSQL to satisfy both filtering and sorting from a single index scan.
3. **Partial Indexes**: Nullable foreign keys or optional correlation columns (e.g., `actor_user_id`, `correlation_id` on `asset_events`) use `WHERE col IS NOT NULL` to minimize index storage overhead ($O(K)$ where $K \le N$).
4. **Timestamp Sorting**: Frequently sorted timestamp columns (`created_at DESC`, `occurred_at DESC`) are indexed to support keyset/limit pagination without in-memory sorts.

## Complexity

- **Lookup / Range Scan**: $O(\log N + M)$ where $N$ is table rows and $M$ is matching rows.
- **Storage Overhead**: $O(N)$ per B-tree index (reduced for partial indexes).
- **Write Overhead**: $O(\log N)$ per index on `INSERT`/`UPDATE`/`DELETE`; indexes are kept minimal and targeted to avoid unnecessary write amplification.

## Verification & Tooling

- **Missing FK & Index Usage Check**:
  ```bash
  ./scripts/analyze_indexes.sh
  ```
- **Slow Query & Sequential Scan Analysis**:
  ```bash
  ./scripts/analyze_slow_queries.sh
  ```

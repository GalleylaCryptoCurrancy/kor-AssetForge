# Testing Guide

This document describes the testing standards, mocking conventions, coverage
requirements, and integration testing setup for `kor-AssetForge`.

## Backend Unit Tests

### Running Unit Tests

```bash
cd backend
go test $(go list ./... | grep -v /tests/performance | grep -v /tests/integration) -v -covermode=atomic -coverprofile=coverage.out
go tool cover -func=coverage.out
```

Generate an HTML coverage report locally:

```bash
go tool cover -html=coverage.out -o coverage.html
```

### Coverage Threshold

CI enforces a minimum **80%** statement coverage across backend unit tests.
Builds fail automatically if total coverage drops below `80.0%`.

### Writing Unit Tests

- Use table-driven tests (`for _, tc := range tests { t.Run(tc.name, ...) }`) for
  validation, calculations, and edge cases.
- Use `backend/testutil/mocks.go` helpers:
  - `testutil.NewTestDB(t, models...)` for isolated in-memory SQLite databases
  - `testutil.NewTestRouter()` for Gin handler tests with `httptest`
  - `testutil.MockContractInvoker` and `testutil.MockEmailService` for external
    blockchain and email dependencies

## Backend Integration Tests

Integration tests live under `backend/tests/integration/` and run against a
real PostgreSQL instance (either via `TEST_DATABASE_URL` /
`SQL_TEST_DATABASE_URL` or `testcontainers-go` when Docker is available).

```bash
cd backend
go test -tags=integration ./tests/integration/... -v
```

See `backend/tests/integration/setup_test.go` for database seeding, cleanup, and
end-to-end API workflow helpers.

## Frontend E2E Tests

Playwright E2E tests live in `frontend/e2e/` and follow the Page Object Model
pattern under `frontend/e2e/page-objects/`.

```bash
cd frontend
npx playwright test
```

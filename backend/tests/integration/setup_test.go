//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stellar/go/strkey"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/parkerwinner/kor-AssetForge/router"
)

// IntegrationEnv holds the live PostgreSQL connection, Gin router, and cleanup hooks.
type IntegrationEnv struct {
	DB      *gorm.DB
	Router  *gin.Engine
	Cleanup func()
}

// NewIntegrationEnv connects to PostgreSQL (via SQL_TEST_DATABASE_URL/TEST_DATABASE_URL
// or a testcontainers-go PostgreSQL instance), runs AutoMigrate, and returns a wired router.
func NewIntegrationEnv(t *testing.T) *IntegrationEnv {
	t.Helper()

	contractID := strkey.MustEncode(strkey.VersionByteContract, bytes.Repeat([]byte{7}, 32))
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	t.Setenv("SOROBAN_ASSET_TOKEN_CONTRACT_ID", contractID)
	t.Setenv("STELLAR_NETWORK", "testnet")
	t.Setenv("GIN_MODE", "test")

	dsn := os.Getenv("SQL_TEST_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("TEST_DATABASE_URL")
	}

	var containerCleanup func()
	if dsn == "" {
		ctx := context.Background()
		pgContainer, err := tcpostgres.Run(ctx,
			"postgres:15-alpine",
			tcpostgres.WithDatabase("assetforge_test"),
			tcpostgres.WithUsername("postgres"),
			tcpostgres.WithPassword("password"),
			testcontainers.WithWaitStrategy(
				wait.ForLog("database system is ready to accept connections").
					WithOccurrence(2).
					WithStartupTimeout(30*time.Second),
			),
		)
		require.NoError(t, err)

		dsn, err = pgContainer.ConnectionString(ctx, "sslmode=disable")
		require.NoError(t, err)
		containerCleanup = func() {
			_ = pgContainer.Terminate(ctx)
		}
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	require.NoError(t, db.AutoMigrate(
		&models.User{},
		&models.UserSession{},
		&models.KYCRecord{},
		&models.Asset{},
		&models.FractionalizationConfig{},
		&models.Listing{},
		&models.Transaction{},
		&models.AuditLog{},
	))

	require.NoError(t, ResetDatabase(db))

	gin.SetMode(gin.TestMode)
	engine := router.SetupRouter(db)

	return &IntegrationEnv{
		DB:     db,
		Router: engine,
		Cleanup: func() {
			_ = ResetDatabase(db)
			sqlDB, _ := db.DB()
			if sqlDB != nil {
				_ = sqlDB.Close()
			}
			if containerCleanup != nil {
				containerCleanup()
			}
		},
	}
}

// ResetDatabase truncates integration tables so each test starts with a clean database.
func ResetDatabase(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	return db.Exec(`TRUNCATE TABLE
		"audit_logs",
		"transactions",
		"listings",
		"fractionalization_configs",
		"assets",
		"kyc_records",
		"user_sessions",
		"users"
		RESTART IDENTITY CASCADE;`).Error
}

// SeedVerifiedUser inserts a KYC-verified user for workflow tests.
func SeedVerifiedUser(t *testing.T, db *gorm.DB, email, username string, seedByte byte) models.User {
	t.Helper()
	addr := strkey.MustEncode(strkey.VersionByteAccountID, bytes.Repeat([]byte{seedByte}, 32))
	user := models.User{
		StellarAddress: addr,
		Email:          email,
		Username:       username,
		PasswordHash:   "$2a$10$abcdefghijklmnopqrstuv",
		KYCVerified:    true,
		EmailVerified:  true,
	}
	require.NoError(t, db.Create(&user).Error)
	return user
}

// DoRequest executes an HTTP request against the integration router.
func (e *IntegrationEnv) DoRequest(t *testing.T, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(encoded)
	} else {
		reader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.Router.ServeHTTP(w, req)
	return w
}

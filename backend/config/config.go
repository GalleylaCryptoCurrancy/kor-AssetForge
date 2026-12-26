package config

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stellar/go/strkey"

	"github.com/parkerwinner/kor-AssetForge/migrations"
	"github.com/parkerwinner/kor-AssetForge/models"
	stellarsvc "github.com/parkerwinner/kor-AssetForge/services/stellar"
	"github.com/parkerwinner/kor-AssetForge/utils"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	defaultDBMaxOpen      = 25
	defaultDBMaxIdle      = 10
	defaultDBMaxLifetime  = 30 * time.Minute
	defaultDBMaxIdleTime  = 5 * time.Minute
	defaultDBConnectRetry = 3
	defaultDBConnectWait  = time.Second

	defaultCacheLockWait = 2 * time.Second
	defaultCacheL1TTL    = 5 * time.Minute

	defaultDatabaseURL = "host=localhost user=postgres password=password dbname=assetforge port=5432 sslmode=disable"

	databasePingTimeout = 5 * time.Second
)

// ============================================================
// Runtime Configuration
// ============================================================

// RuntimeConfig contains mandatory settings shared by HTTP and WebSocket startup.
type RuntimeConfig struct {
	JWTSecret            string
	AssetTokenContractID string
}

// LoadRuntimeConfig validates required settings before connecting to services.
// Secrets are never included in errors or warnings.
func LoadRuntimeConfig() (RuntimeConfig, error) {
	cfg := RuntimeConfig{
		JWTSecret:            os.Getenv("JWT_SECRET"),
		AssetTokenContractID: os.Getenv("SOROBAN_ASSET_TOKEN_CONTRACT_ID"),
	}

	if err := ValidateJWTSecret(cfg.JWTSecret); err != nil {
		return RuntimeConfig{}, err
	}

	if err := ValidateAssetTokenContractID(cfg.AssetTokenContractID); err != nil {
		return RuntimeConfig{}, err
	}

	if weakJWTSecret(cfg.JWTSecret) {
		log.Print("Warning: JWT_SECRET appears weak; generate a random secret with scripts/generate_jwt_secret.sh")
	}

	return cfg, nil
}

// ValidateJWTSecret validates the JWT signing secret.
func ValidateJWTSecret(secret string) error {
	if strings.TrimSpace(secret) == "" {
		return fmt.Errorf("JWT_SECRET is required; generate one with scripts/generate_jwt_secret.sh")
	}

	if utf8.RuneCountInString(secret) < 32 {
		return fmt.Errorf("JWT_SECRET must contain at least 32 characters")
	}

	return nil
}

// weakJWTSecret detects common weak secret patterns.
func weakJWTSecret(secret string) bool {
	lower := strings.ToLower(secret)

	markers := []string{
		"secret",
		"password",
		"change",
		"example",
		"your-",
	}

	for _, marker := range markers {
		if strings.Contains(lower, marker) {
			return true
		}
	}

	unique := make(map[rune]struct{})

	for _, char := range secret {
		unique[char] = struct{}{}
	}

	return len(unique) < 8
}

// ValidateAssetTokenContractID validates Stellar contract addresses.
func ValidateAssetTokenContractID(contractID string) error {
	if contractID == "" {
		return fmt.Errorf(
			"SOROBAN_ASSET_TOKEN_CONTRACT_ID is required; set it to the deployed asset-token contract address",
		)
	}

	payload, err := strkey.Decode(
		strkey.VersionByteContract,
		contractID,
	)

	if err != nil ||
		len(payload) != 32 ||
		len(contractID) != 56 ||
		contractID != strings.ToUpper(contractID) {

		return fmt.Errorf(
			"SOROBAN_ASSET_TOKEN_CONTRACT_ID must be a valid 56-character Stellar contract address (C...) with a valid checksum",
		)
	}

	return nil
}

// ============================================================
// Database Pool Configuration
// ============================================================

// DBPoolConfig keeps production pool sizing explicit and environment-driven.
type DBPoolConfig struct {
	MaxOpen      int
	MaxIdle      int
	MaxLifetime  time.Duration
	MaxIdleTime  time.Duration
	ConnectRetry int
	ConnectWait  time.Duration
}

// Validate checks that connection pool bounds are physically meaningful.
func (c *DBPoolConfig) Validate() error {
	if c.MaxOpen <= 0 {
		return fmt.Errorf(
			"DB_MAX_OPEN_CONNS must be greater than 0, got %d",
			c.MaxOpen,
		)
	}

	if c.MaxIdle < 0 {
		return fmt.Errorf(
			"DB_MAX_IDLE_CONNS cannot be negative, got %d",
			c.MaxIdle,
		)
	}

	if c.ConnectRetry < 0 {
		return fmt.Errorf(
			"DB_CONNECT_RETRIES cannot be negative, got %d",
			c.ConnectRetry,
		)
	}

	if c.MaxLifetime < 0 {
		return fmt.Errorf(
			"DB_CONN_MAX_LIFETIME cannot be negative",
		)
	}

	if c.MaxIdleTime < 0 {
		return fmt.Errorf(
			"DB_CONN_MAX_IDLE_TIME cannot be negative",
		)
	}

	if c.ConnectWait < 0 {
		return fmt.Errorf(
			"DB_CONNECT_RETRY_WAIT cannot be negative",
		)
	}

	return nil
}

// CheckWarnings inspects pool settings and logs actionable warnings.
func (c *DBPoolConfig) CheckWarnings() []string {
	var warnings []string

	warn := func(message string) {
		warnings = append(warnings, message)
		log.Printf("Warning: %s", message)
	}

	if c.MaxIdle > c.MaxOpen {
		warn(fmt.Sprintf(
			"DB_MAX_IDLE_CONNS (%d) exceeds DB_MAX_OPEN_CONNS (%d); capping MaxIdle to MaxOpen",
			c.MaxIdle,
			c.MaxOpen,
		))

		c.MaxIdle = c.MaxOpen
	}

	if c.MaxOpen > 100 {
		warn(fmt.Sprintf(
			"DB_MAX_OPEN_CONNS (%d) is high; ensure PostgreSQL max_connections is sized to support all application instances",
			c.MaxOpen,
		))
	}

	if c.MaxOpen < 5 {
		warn(fmt.Sprintf(
			"DB_MAX_OPEN_CONNS (%d) is very low (< 5); this may lead to connection pool starvation under concurrent load",
			c.MaxOpen,
		))
	}

	if c.MaxLifetime == 0 {
		warn(
			"DB_CONN_MAX_LIFETIME is 0 (unlimited); connections will never be recycled",
		)
	}

	if c.MaxLifetime > 0 && c.MaxIdleTime > c.MaxLifetime {
		warn(fmt.Sprintf(
			"DB_CONN_MAX_IDLE_TIME (%v) is greater than DB_CONN_MAX_LIFETIME (%v); idle connections will be recycled by max lifetime first",
			c.MaxIdleTime,
			c.MaxLifetime,
		))
	}

	return warnings
}

// LoadDBPoolConfig loads database pool settings from environment variables.
func LoadDBPoolConfig() DBPoolConfig {
	cfg := DBPoolConfig{
		MaxOpen:      envInt("DB_MAX_OPEN_CONNS", defaultDBMaxOpen),
		MaxIdle:      envInt("DB_MAX_IDLE_CONNS", defaultDBMaxIdle),
		MaxLifetime:  envDuration("DB_CONN_MAX_LIFETIME", defaultDBMaxLifetime),
		MaxIdleTime:  envDuration("DB_CONN_MAX_IDLE_TIME", defaultDBMaxIdleTime),
		ConnectRetry: envIntAllowZero("DB_CONNECT_RETRIES", defaultDBConnectRetry),
		ConnectWait:  envDuration("DB_CONNECT_RETRY_WAIT", defaultDBConnectWait),
	}

	if err := cfg.Validate(); err != nil {
		log.Printf(
			"Warning: invalid database pool configuration: %v; applying safe defaults",
			err,
		)

		if cfg.MaxOpen <= 0 {
			cfg.MaxOpen = defaultDBMaxOpen
		}

		if cfg.MaxIdle < 0 {
			cfg.MaxIdle = defaultDBMaxIdle
		}

		if cfg.ConnectRetry < 0 {
			cfg.ConnectRetry = defaultDBConnectRetry
		}

		if cfg.MaxLifetime < 0 {
			cfg.MaxLifetime = defaultDBMaxLifetime
		}

		if cfg.MaxIdleTime < 0 {
			cfg.MaxIdleTime = defaultDBMaxIdleTime
		}

		if cfg.ConnectWait < 0 {
			cfg.ConnectWait = defaultDBConnectWait
		}
	}

	cfg.CheckWarnings()

	return cfg
}

// apply configures the underlying SQL connection pool.
func (c DBPoolConfig) apply(db *sql.DB) {
	if c.MaxOpen > 0 {
		db.SetMaxOpenConns(c.MaxOpen)
	}

	if c.MaxIdle >= 0 {
		db.SetMaxIdleConns(c.MaxIdle)
	}

	db.SetConnMaxLifetime(c.MaxLifetime)
	db.SetConnMaxIdleTime(c.MaxIdleTime)
}

// ============================================================
// Environment Helpers
// ============================================================

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))

	if err == nil && value > 0 {
		return value
	}

	return fallback
}

// envIntAllowZero allows zero while rejecting negative and invalid values.
func envIntAllowZero(key string, fallback int) int {
	raw := os.Getenv(key)

	if raw == "" {
		return fallback
	}

	value, err := strconv.Atoi(raw)

	if err != nil || value < 0 {
		return fallback
	}

	return value
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value, err := time.ParseDuration(os.Getenv(key))

	if err == nil && value > 0 {
		return value
	}

	return fallback
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)

	if err != nil {
		return fallback
	}

	return parsed
}

// ============================================================
// Cache Configuration
// ============================================================

// CacheConfig holds configuration for L1 in-memory and L2 Redis caching.
type CacheConfig struct {
	// L1 in-memory cache configuration.
	L1MaxEntries   int
	L1MaxSizeBytes int64
	L1DefaultTTL   time.Duration

	// Redis resilience and fallback configuration.
	RedisFallbackEnabled         bool
	RedisCircuitBreakerThreshold int
	RedisCircuitBreakerTimeout   time.Duration
	RedisHealthCheckInterval     time.Duration
}

// LoadCacheConfig loads cache settings from environment variables.
func LoadCacheConfig() CacheConfig {
	return CacheConfig{
		L1MaxEntries:                 envInt("CACHE_L1_MAX_ENTRIES", 10000),
		L1MaxSizeBytes:               int64(envInt("CACHE_L1_MAX_SIZE_MB", 64)) * 1024 * 1024,
		L1DefaultTTL:                 envDuration("CACHE_L1_DEFAULT_TTL", defaultCacheL1TTL),
		RedisFallbackEnabled:         envBool("CACHE_REDIS_FALLBACK_ENABLED", true),
		RedisCircuitBreakerThreshold: envInt("CACHE_REDIS_CB_THRESHOLD", 5),
		RedisCircuitBreakerTimeout:   envDuration("CACHE_REDIS_CB_TIMEOUT", 30*time.Second),
		RedisHealthCheckInterval:     envDuration("CACHE_REDIS_HEALTH_INTERVAL", 15*time.Second),
	}
}

// CacheLockWaitTimeout returns how long a request waits on another instance's
// distributed cache-regeneration lock before falling back to stale data or a miss.
func CacheLockWaitTimeout() time.Duration {
	return envDuration(
		"CACHE_LOCK_WAIT_TIMEOUT",
		defaultCacheLockWait,
	)
}

// ============================================================
// Database Initialization
// ============================================================

// InitDB initializes the database connection, runs SQL migrations,
// then GORM AutoMigrate.
//
// Existing public function signature is preserved.
func InitDB() (*gorm.DB, error) {
	dsn := LoadDatabaseURL()

	if dsn == "" {
		dsn = defaultDatabaseURL
	}

	poolConfig := LoadDBPoolConfig()

	// Open raw PostgreSQL connection for versioned SQL migrations.
	rawDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to open database: %w",
			err,
		)
	}

	poolConfig.apply(rawDB)

	if err := pingWithRetry(rawDB, poolConfig); err != nil {
		_ = rawDB.Close()
		return nil, err
	}

	// SQL migrations must complete before GORM AutoMigrate.
	if err := migrations.New(rawDB).Up(); err != nil {
		_ = rawDB.Close()

		return nil, fmt.Errorf(
			"failed to apply migrations: %w",
			err,
		)
	}

	_ = rawDB.Close()

	// Open GORM connection for application queries.
	db, err := openGORMWithRetry(dsn, poolConfig)
	if err != nil {
		return nil, err
	}

	// GORM AutoMigrate handles model changes after SQL migrations.
	if err := autoMigrateModels(db); err != nil {
		sqlDB, closeErr := db.DB()
		if closeErr == nil {
			_ = sqlDB.Close()
		}

		return nil, fmt.Errorf(
			"failed to auto-migrate models: %w",
			err,
		)
	}

	return db, nil
}

// openGORMWithRetry opens and validates the GORM database connection.
func openGORMWithRetry(
	dsn string,
	poolConfig DBPoolConfig,
) (*gorm.DB, error) {

	attempts := poolConfig.ConnectRetry
	if attempts < 1 {
		attempts = 1
	}

	var (
		db  *gorm.DB
		err error
	)

	for attempt := 0; attempt < attempts; attempt++ {
		db, err = gorm.Open(
			postgres.Open(dsn),
			&gorm.Config{},
		)

		if err == nil {
			var sqlDB *sql.DB

			sqlDB, err = db.DB()

			if err == nil {
				poolConfig.apply(sqlDB)

				err = pingWithRetry(
					sqlDB,
					DBPoolConfig{
						ConnectRetry: 1,
						ConnectWait:  poolConfig.ConnectWait,
					},
				)
			}

			if err == nil {
				return db, nil
			}

			if db != nil {
				if sqlDB != nil {
					_ = sqlDB.Close()
				}
			}
		}

		if attempt+1 < attempts {
			time.Sleep(
				poolConfig.ConnectWait * time.Duration(attempt+1),
			)
		}
	}

	return nil, fmt.Errorf(
		"failed to connect to database after %d attempts: %w",
		attempts,
		err,
	)
}

// pingWithRetry performs database health checks with retry support.
func pingWithRetry(
	db *sql.DB,
	config DBPoolConfig,
) error {

	attempts := config.ConnectRetry

	if attempts < 1 {
		attempts = 1
	}

	var lastErr error

	for attempt := 0; attempt < attempts; attempt++ {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			databasePingTimeout,
		)

		lastErr = db.PingContext(ctx)

		cancel()

		if lastErr == nil {
			return nil
		}

		if attempt+1 < attempts {
			time.Sleep(
				config.ConnectWait * time.Duration(attempt+1),
			)
		}
	}

	return fmt.Errorf(
		"database health check failed: %w",
		lastErr,
	)
}

// autoMigrateModels registers all application database models.
func autoMigrateModels(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.Asset{},
		&models.AssetEvent{},
		&models.Listing{},
		&models.Transaction{},
		&models.User{},
		&models.UserBalance{},
		&models.UserSession{},

		// KYC / AML models.
		&models.KYCRecord{},
		&models.KYCDocument{},
		&models.AMLScreening{},
		&models.ComplianceAuditLog{},

		// Batch transaction model.
		&models.BatchTransaction{},
		&models.SearchAnalytics{},

		// Event indexer models.
		&models.IndexedEvent{},
		&models.EventCheckpoint{},

		// GDPR export models.
		&models.ExportJob{},

		// Dynamic fee configuration models.
		&models.FeeConfig{},
		&models.FeeAuditLog{},

		// Approval workflow models.
		&models.ApprovalWorkflow{},
		&models.ApprovalStep{},
		&models.ApprovalRequest{},
		&models.ApprovalAction{},
		&models.AuditLog{},

		// Taxonomy models.
		&models.Category{},
		&models.AssetCategory{},
		&models.Tag{},
		&models.AssetTag{},

		// Watchlist models.
		&models.Watchlist{},
		&models.WatchlistItem{},

		// User activity models.
		&models.UserActivity{},

		// Recommendation history.
		&models.UserInteraction{},
		&models.UserPreference{},
		&models.AssetRecommendation{},

		// Email template models.
		&models.EmailTemplate{},
		&models.EmailTemplateVersion{},
		&models.EmailTemplateVariant{},

		// Asset comparison history.
		&models.ComparisonHistory{},

		// Performance metrics models.
		&models.AssetDividend{},
		&models.PerformanceMetric{},

		// Referral program models.
		&models.ReferralCode{},
		&models.Referral{},
		&models.ReferralReward{},

		// Email delivery and tracking models.
		&models.EmailDelivery{},
		&models.EmailSuppression{},
	)
}

// ============================================================
// Stellar Client
// ============================================================

// InitStellarClient initializes the Stellar client.
func InitStellarClient() (*utils.StellarClient, error) {
	horizonURL := os.Getenv("STELLAR_HORIZON_URL")

	networkType := os.Getenv("STELLAR_NETWORK")

	if networkType == "" {
		networkType = "testnet"
	}

	client, err := utils.NewStellarClient(
		horizonURL,
		networkType,
	)
	if err != nil {
		return nil, err
	}

	// Route Horizon calls through the retry/circuit-breaker transport (#475).
	logger, logErr := zap.NewProduction()
	if logErr != nil {
		logger = zap.NewNop()
	}
	client.HorizonClient = stellarsvc.NewHorizonClient(
		client.HorizonClient.HorizonURL,
		LoadHorizonRetryConfig(),
		logger.With(zap.String("component", "horizon")),
	)

	return client, nil
}

// LoadHorizonRetryConfig loads the Horizon retry and circuit-breaker policy.
//
//	HORIZON_MAX_RETRIES          retries after the first attempt (default 3, 0 disables)
//	HORIZON_RETRY_BACKOFF        initial backoff, doubled each retry (default 1s)
//	HORIZON_RETRY_MAX_BACKOFF    cap for a single backoff (default 30s)
//	HORIZON_REQUEST_TIMEOUT      per-attempt response header timeout (default 10s)
//	HORIZON_CB_THRESHOLD         consecutive failures that open the breaker (default 5)
//	HORIZON_CB_COOLDOWN          time the breaker stays open (default 30s)
func LoadHorizonRetryConfig() stellarsvc.RetryConfig {
	return stellarsvc.RetryConfig{
		MaxRetries:       envIntAllowZero("HORIZON_MAX_RETRIES", stellarsvc.DefaultHorizonMaxRetries),
		InitialBackoff:   envDuration("HORIZON_RETRY_BACKOFF", stellarsvc.DefaultHorizonInitialBackoff),
		MaxBackoff:       envDuration("HORIZON_RETRY_MAX_BACKOFF", stellarsvc.DefaultHorizonMaxBackoff),
		RequestTimeout:   envDuration("HORIZON_REQUEST_TIMEOUT", stellarsvc.DefaultHorizonRequestTimeout),
		BreakerThreshold: envInt("HORIZON_CB_THRESHOLD", stellarsvc.DefaultHorizonBreakerThreshold),
		BreakerCooldown:  envDuration("HORIZON_CB_COOLDOWN", stellarsvc.DefaultHorizonBreakerCooldown),
	}
}

// ============================================================
// Cache Warming
// ============================================================

// WarmCacheEntries returns the list of keys to pre-populate on startup.
// Loaders hit the database and store results in the cache manager.
func WarmCacheEntries(db *gorm.DB) []utils.WarmEntry {
	return []utils.WarmEntry{
		{
			Key: "kor:asset:list:page1",
			TTL: 5 * time.Minute,

			Loader: func() (interface{}, error) {
				var assets []models.Asset

				if err := db.
					Order("created_at DESC").
					Limit(10).
					Find(&assets).Error; err != nil {

					return nil, err
				}

				var total int64

				if err := db.
					Model(&models.Asset{}).
					Count(&total).Error; err != nil {

					return nil, err
				}

				return map[string]interface{}{
					"limit": 10,
					"page":  1,
					"total": total,
					"data":  assets,
				}, nil
			},
		},
	}
}

// ============================================================
// Compression Configuration (#535)
// ============================================================

// CompressionConfig holds HTTP response compression settings.
type CompressionConfig struct {
	Enabled bool
	Level   int
	MinSize int
}

// LoadCompressionConfig reads compression settings from environment variables.
// Defaults: enabled=true, level=5 (balanced CPU vs size), minSize=1024 bytes.
func LoadCompressionConfig() CompressionConfig {
	enabled := true
	if raw := strings.TrimSpace(os.Getenv("COMPRESSION_ENABLED")); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			enabled = parsed
		}
	}

	level := 5
	if raw := strings.TrimSpace(os.Getenv("COMPRESSION_LEVEL")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 1 && parsed <= 9 {
			level = parsed
		}
	}

	minSize := 1024
	if raw := strings.TrimSpace(os.Getenv("COMPRESSION_MIN_SIZE")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 0 {
			minSize = parsed
		}
	}

	return CompressionConfig{
		Enabled: enabled,
		Level:   level,
		MinSize: minSize,
	}
}

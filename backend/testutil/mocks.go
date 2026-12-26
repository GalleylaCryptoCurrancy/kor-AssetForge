package testutil

import (
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// NewTestDB opens an isolated in-memory SQLite database, runs AutoMigrate for
// the provided models, and registers cleanup on t.Cleanup.
func NewTestDB(t *testing.T, models ...interface{}) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	if len(models) > 0 {
		require.NoError(t, db.AutoMigrate(models...))
	}
	return db
}

// NewTestRouter returns a Gin engine configured in test mode.
func NewTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// MockContractInvoker records Soroban contract invocations for unit tests.
type MockContractInvoker struct {
	mu      sync.Mutex
	Calls   []ContractCall
	TxHash  string
	NextErr error
}

// ContractCall captures a single InvokeContract call.
type ContractCall struct {
	ContractID string
	Method     string
	Args       []interface{}
}

// InvokeContract implements the contract invoker interface used by handlers.
func (m *MockContractInvoker) InvokeContract(contractID, method string, args []interface{}) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Calls = append(m.Calls, ContractCall{
		ContractID: contractID,
		Method:     method,
		Args:       args,
	})
	if m.NextErr != nil {
		return "", m.NextErr
	}
	if m.TxHash != "" {
		return m.TxHash, nil
	}
	return "mock-tx-hash", nil
}

// MockEmailService records outbound email calls without sending real mail.
type MockEmailService struct {
	mu       sync.Mutex
	Sent     []string
	NextErr  error
}

func (m *MockEmailService) record(kind string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Sent = append(m.Sent, kind)
	return m.NextErr
}

func (m *MockEmailService) SendVerificationEmail(_, _, _ string) error {
	return m.record("verification")
}

func (m *MockEmailService) SendKYCStatusUpdate(_, _, _, _ string) error {
	return m.record("kyc_status")
}

func (m *MockEmailService) SendTransactionConfirmation(_, _, _ string, _ int64, _ uint, _, _ string) error {
	return m.record("tx_confirmation")
}

func (m *MockEmailService) SendApprovalPendingEmail(_, _ string, _ uint, _ time.Time) error {
	return m.record("approval_pending")
}

func (m *MockEmailService) SendScheduledReportEmail(_ []string, _, _, _, _ string) error {
	return m.record("scheduled_report")
}

func (m *MockEmailService) SendGDPRDataExportLink(_, _, _ string) error {
	return m.record("gdpr_export")
}

func (m *MockEmailService) SendCustomEmail(_, _, _, _, _ string) error {
	return m.record("custom")
}

package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/parkerwinner/kor-AssetForge/jobs/tasks"
	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/parkerwinner/kor-AssetForge/services"
	"github.com/parkerwinner/kor-AssetForge/validator"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type recordingEnqueuer struct {
	tasks []*asynq.Task
	err   error
}

func (r *recordingEnqueuer) Enqueue(task *asynq.Task, _ ...asynq.Option) (*asynq.TaskInfo, error) {
	r.tasks = append(r.tasks, task)
	if r.err != nil {
		return nil, r.err
	}
	return &asynq.TaskInfo{ID: "job-1"}, nil
}

type countingAML struct{ calls int }

func (c *countingAML) Screen(string, string, string) (*services.AMLResult, error) {
	c.calls++
	return &services.AMLResult{ScreeningID: "s", Status: "clear", RiskLevel: "low", ScreenedAt: time.Now()}, nil
}

func (c *countingAML) Lists() []string { return []string{"OFAC"} }

func kycFixture(t *testing.T) (*KYCHandler, *gorm.DB, *countingAML) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	require.NoError(t, validator.Init())
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&models.KYCRecord{}, &models.AMLScreening{}, &models.ComplianceAuditLog{}))
	aml := &countingAML{}
	return NewKYCHandler(db, services.NewMockKYCProvider(), nil, aml), db, aml
}

func submitKYC(t *testing.T, h *KYCHandler) (int, map[string]interface{}) {
	t.Helper()
	r := gin.New()
	r.POST("/kyc/submit", h.SubmitKYC)
	body, _ := json.Marshal(map[string]interface{}{
		"user_id": 3, "full_name": "Ada Obi", "date_of_birth": "1990-01-01",
		"nationality": "NG", "document_type": "passport", "document_number": "A123",
	})
	req := httptest.NewRequest(http.MethodPost, "/kyc/submit", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return w.Code, resp
}

func TestSubmitKYCQueuesAMLScreening(t *testing.T) {
	h, db, aml := kycFixture(t)
	q := &recordingEnqueuer{}
	h.SetJobQueue(q)

	code, resp := submitKYC(t, h)

	require.Equal(t, http.StatusCreated, code)
	require.Equal(t, "pending", resp["aml_screening_status"])
	require.NotContains(t, resp, "aml_risk_level")
	require.Zero(t, aml.calls)
	require.Len(t, q.tasks, 1)
	require.Equal(t, tasks.TypeAMLScreen, q.tasks[0].Type())
	var payload tasks.AMLScreenPayload
	require.NoError(t, json.Unmarshal(q.tasks[0].Payload(), &payload))
	require.EqualValues(t, resp["kyc_record_id"], payload.KYCRecordID)
	var screenings int64
	require.NoError(t, db.Model(&models.AMLScreening{}).Count(&screenings).Error)
	require.Zero(t, screenings)
}

func TestSubmitKYCScreensInlineWhenEnqueueFails(t *testing.T) {
	h, db, aml := kycFixture(t)
	h.SetJobQueue(&recordingEnqueuer{err: errors.New("redis down")})

	code, resp := submitKYC(t, h)

	require.Equal(t, http.StatusCreated, code)
	require.Equal(t, "clear", resp["aml_screening_status"])
	require.Equal(t, 1, aml.calls)
	var screenings int64
	require.NoError(t, db.Model(&models.AMLScreening{}).Count(&screenings).Error)
	require.EqualValues(t, 1, screenings)
}

func TestSubmitKYCScreensInlineWithoutQueue(t *testing.T) {
	h, _, aml := kycFixture(t)

	code, resp := submitKYC(t, h)

	require.Equal(t, http.StatusCreated, code)
	require.Equal(t, "clear", resp["aml_screening_status"])
	require.Equal(t, "low", resp["aml_risk_level"])
	require.Equal(t, 1, aml.calls)
}

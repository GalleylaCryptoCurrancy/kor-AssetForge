package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/hibiken/asynq"
	"github.com/parkerwinner/kor-AssetForge/handlers/auth"
	"github.com/parkerwinner/kor-AssetForge/models"
	"github.com/stretchr/testify/require"
)

type fakeInspector struct {
	queues     []string
	queuesErr  error
	queueInfo  map[string]*asynq.QueueInfo
	infoErr    error
	tasks      map[string][]*asynq.TaskInfo // by state
	listErr    error
	task       *asynq.TaskInfo
	taskErr    error
	runErr     error
	ranQueue   string
	ranID      string
	listedFrom string
}

func (f *fakeInspector) Queues() ([]string, error) { return f.queues, f.queuesErr }
func (f *fakeInspector) GetQueueInfo(q string) (*asynq.QueueInfo, error) {
	return f.queueInfo[q], f.infoErr
}
func (f *fakeInspector) GetTaskInfo(q, id string) (*asynq.TaskInfo, error) { return f.task, f.taskErr }
func (f *fakeInspector) list(state, q string) ([]*asynq.TaskInfo, error) {
	f.listedFrom = state + ":" + q
	return f.tasks[state], f.listErr
}
func (f *fakeInspector) ListPendingTasks(q string, _ ...asynq.ListOption) ([]*asynq.TaskInfo, error) {
	return f.list("pending", q)
}
func (f *fakeInspector) ListActiveTasks(q string, _ ...asynq.ListOption) ([]*asynq.TaskInfo, error) {
	return f.list("active", q)
}
func (f *fakeInspector) ListScheduledTasks(q string, _ ...asynq.ListOption) ([]*asynq.TaskInfo, error) {
	return f.list("scheduled", q)
}
func (f *fakeInspector) ListRetryTasks(q string, _ ...asynq.ListOption) ([]*asynq.TaskInfo, error) {
	return f.list("retry", q)
}
func (f *fakeInspector) ListArchivedTasks(q string, _ ...asynq.ListOption) ([]*asynq.TaskInfo, error) {
	return f.list("archived", q)
}
func (f *fakeInspector) ListCompletedTasks(q string, _ ...asynq.ListOption) ([]*asynq.TaskInfo, error) {
	return f.list("completed", q)
}
func (f *fakeInspector) RunTask(q, id string) error {
	f.ranQueue, f.ranID = q, id
	return f.runErr
}

const jobsTestSecret = "jobs-test-secret-0123456789abcdef"

func jobsRouter(insp jobInspector) *gin.Engine {
	gin.SetMode(gin.TestMode)
	mw := auth.NewAuthMiddleware(jobsTestSecret)
	r := gin.New()
	admin := r.Group("", mw.JWTAuth(), mw.RequireRole(models.RoleAdmin))
	h := NewJobsHandler(insp)
	admin.GET("/admin/jobs", h.ListQueues)
	admin.GET("/admin/jobs/:queue/tasks", h.ListTasks)
	admin.GET("/admin/jobs/:queue/tasks/:id", h.GetTask)
	admin.POST("/admin/jobs/:queue/tasks/:id/run", h.RunTask)
	return r
}

func bearer(t *testing.T, role models.UserRole) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"type": "access", "user_id": 1, "role": string(role), "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(jobsTestSecret))
	require.NoError(t, err)
	return "Bearer " + tok
}

func jobsCall(t *testing.T, r *gin.Engine, method, path, authz string) (int, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var body map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	return w.Code, body
}

func TestJobsAPIRequiresAdmin(t *testing.T) {
	r := jobsRouter(&fakeInspector{})
	code, _ := jobsCall(t, r, http.MethodGet, "/admin/jobs", "")
	require.Equal(t, http.StatusUnauthorized, code)
	code, _ = jobsCall(t, r, http.MethodGet, "/admin/jobs", bearer(t, models.RoleUser))
	require.Equal(t, http.StatusForbidden, code)
}

func TestListQueues(t *testing.T) {
	insp := &fakeInspector{
		queues: []string{"critical"},
		queueInfo: map[string]*asynq.QueueInfo{"critical": {
			Queue: "critical", Size: 7, Pending: 3, Retry: 2, Archived: 1, Failed: 4, FailedTotal: 9, Latency: 2 * time.Second,
		}},
	}
	code, body := jobsCall(t, jobsRouter(insp), http.MethodGet, "/admin/jobs", bearer(t, models.RoleAdmin))

	require.Equal(t, http.StatusOK, code)
	q := body["queues"].([]interface{})[0].(map[string]interface{})
	require.Equal(t, "critical", q["queue"])
	require.EqualValues(t, 7, q["size"])
	require.EqualValues(t, 2, q["retry"])
	require.EqualValues(t, 1, q["archived"])
	require.EqualValues(t, 4, q["failed_today"])
	require.EqualValues(t, 9, q["failed_total"])
	require.EqualValues(t, 2, q["latency_seconds"])
}

func TestListQueuesErrors(t *testing.T) {
	admin := bearer(t, models.RoleAdmin)
	code, _ := jobsCall(t, jobsRouter(&fakeInspector{queuesErr: errors.New("redis down")}), http.MethodGet, "/admin/jobs", admin)
	require.Equal(t, http.StatusInternalServerError, code)

	code, _ = jobsCall(t, jobsRouter(&fakeInspector{queues: []string{"default"}, infoErr: errors.New("x")}), http.MethodGet, "/admin/jobs", admin)
	require.Equal(t, http.StatusInternalServerError, code)
}

func TestListTasksDefaultsToArchived(t *testing.T) {
	failedAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	insp := &fakeInspector{tasks: map[string][]*asynq.TaskInfo{"archived": {{
		ID: "t1", Queue: "critical", Type: "compliance:aml_screen", State: asynq.TaskStateArchived,
		MaxRetry: 5, Retried: 5, LastErr: "provider down", LastFailedAt: failedAt,
	}}}}
	code, body := jobsCall(t, jobsRouter(insp), http.MethodGet, "/admin/jobs/critical/tasks", bearer(t, models.RoleAdmin))

	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "archived:critical", insp.listedFrom)
	require.Equal(t, "archived", body["state"])
	task := body["tasks"].([]interface{})[0].(map[string]interface{})
	require.Equal(t, "t1", task["id"])
	require.Equal(t, "archived", task["state"])
	require.Equal(t, "provider down", task["last_error"])
	require.EqualValues(t, 5, task["retried"])
	require.Equal(t, failedAt.Format(time.RFC3339), task["last_failed_at"])
	require.Nil(t, task["completed_at"])
}

func TestListTasksEveryState(t *testing.T) {
	admin := bearer(t, models.RoleAdmin)
	for _, state := range []string{"pending", "active", "scheduled", "retry", "archived", "completed"} {
		insp := &fakeInspector{}
		code, body := jobsCall(t, jobsRouter(insp), http.MethodGet, "/admin/jobs/default/tasks?state="+state+"&page=2&limit=5", admin)
		require.Equal(t, http.StatusOK, code, state)
		require.Equal(t, state+":default", insp.listedFrom)
		require.EqualValues(t, 2, body["page"])
		require.EqualValues(t, 5, body["limit"])
		require.Empty(t, body["tasks"])
	}
}

func TestListTasksValidation(t *testing.T) {
	admin := bearer(t, models.RoleAdmin)
	for _, q := range []string{"state=failed", "page=0", "limit=101", "limit=abc"} {
		insp := &fakeInspector{}
		code, _ := jobsCall(t, jobsRouter(insp), http.MethodGet, "/admin/jobs/default/tasks?"+q, admin)
		require.Equal(t, http.StatusBadRequest, code, q)
		require.Empty(t, insp.listedFrom, q)
	}
}

func TestListTasksInspectorErrors(t *testing.T) {
	admin := bearer(t, models.RoleAdmin)
	code, _ := jobsCall(t, jobsRouter(&fakeInspector{listErr: fmt.Errorf("asynq: %w", asynq.ErrQueueNotFound)}), http.MethodGet, "/admin/jobs/nope/tasks", admin)
	require.Equal(t, http.StatusNotFound, code)
	code, _ = jobsCall(t, jobsRouter(&fakeInspector{listErr: errors.New("redis down")}), http.MethodGet, "/admin/jobs/default/tasks", admin)
	require.Equal(t, http.StatusInternalServerError, code)
}

func TestGetTask(t *testing.T) {
	admin := bearer(t, models.RoleAdmin)
	insp := &fakeInspector{task: &asynq.TaskInfo{ID: "t9", Queue: "default", Type: "email:deliver", State: asynq.TaskStateRetry, Retried: 2, MaxRetry: 8}}
	code, body := jobsCall(t, jobsRouter(insp), http.MethodGet, "/admin/jobs/default/tasks/t9", admin)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "retry", body["state"])
	require.Equal(t, "email:deliver", body["type"])

	code, _ = jobsCall(t, jobsRouter(&fakeInspector{taskErr: fmt.Errorf("asynq: %w", asynq.ErrTaskNotFound)}), http.MethodGet, "/admin/jobs/default/tasks/x", admin)
	require.Equal(t, http.StatusNotFound, code)
}

func TestRunTask(t *testing.T) {
	admin := bearer(t, models.RoleAdmin)
	insp := &fakeInspector{task: &asynq.TaskInfo{ID: "t1", Queue: "critical", State: asynq.TaskStateArchived}}
	code, _ := jobsCall(t, jobsRouter(insp), http.MethodPost, "/admin/jobs/critical/tasks/t1/run", admin)
	require.Equal(t, http.StatusAccepted, code)
	require.Equal(t, "critical", insp.ranQueue)
	require.Equal(t, "t1", insp.ranID)
}

func TestRunTaskConflictsAndErrors(t *testing.T) {
	admin := bearer(t, models.RoleAdmin)
	for _, state := range []asynq.TaskState{asynq.TaskStatePending, asynq.TaskStateActive} {
		insp := &fakeInspector{task: &asynq.TaskInfo{ID: "t1", Queue: "critical", State: state}}
		code, _ := jobsCall(t, jobsRouter(insp), http.MethodPost, "/admin/jobs/critical/tasks/t1/run", admin)
		require.Equal(t, http.StatusConflict, code)
		require.Empty(t, insp.ranID)
	}

	code, _ := jobsCall(t, jobsRouter(&fakeInspector{taskErr: fmt.Errorf("asynq: %w", asynq.ErrTaskNotFound)}), http.MethodPost, "/admin/jobs/critical/tasks/x/run", admin)
	require.Equal(t, http.StatusNotFound, code)

	insp := &fakeInspector{task: &asynq.TaskInfo{ID: "t1", Queue: "critical", State: asynq.TaskStateRetry}, runErr: errors.New("redis down")}
	code, _ = jobsCall(t, jobsRouter(insp), http.MethodPost, "/admin/jobs/critical/tasks/t1/run", admin)
	require.Equal(t, http.StatusInternalServerError, code)
}

package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
)

// jobInspector is the part of *asynq.Inspector the jobs API uses.
type jobInspector interface {
	Queues() ([]string, error)
	GetQueueInfo(queue string) (*asynq.QueueInfo, error)
	GetTaskInfo(queue, id string) (*asynq.TaskInfo, error)
	ListPendingTasks(queue string, opts ...asynq.ListOption) ([]*asynq.TaskInfo, error)
	ListActiveTasks(queue string, opts ...asynq.ListOption) ([]*asynq.TaskInfo, error)
	ListScheduledTasks(queue string, opts ...asynq.ListOption) ([]*asynq.TaskInfo, error)
	ListRetryTasks(queue string, opts ...asynq.ListOption) ([]*asynq.TaskInfo, error)
	ListArchivedTasks(queue string, opts ...asynq.ListOption) ([]*asynq.TaskInfo, error)
	ListCompletedTasks(queue string, opts ...asynq.ListOption) ([]*asynq.TaskInfo, error)
	RunTask(queue, id string) error
}

// JobsHandler exposes background job status to administrators.
type JobsHandler struct {
	inspector jobInspector
}

func NewJobsHandler(inspector jobInspector) *JobsHandler {
	return &JobsHandler{inspector: inspector}
}

// ListQueues handles GET /admin/jobs
// @Summary Background job queues
// @Description Per-queue counts of pending, active, retrying and archived (failed) jobs.
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} apperrors.ErrorResponse
// @Failure 403 {object} apperrors.ErrorResponse
// @Failure 500 {object} apperrors.ErrorResponse
// @Router /admin/jobs [get]
func (h *JobsHandler) ListQueues(c *gin.Context) {
	names, err := h.inspector.Queues()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list job queues"})
		return
	}
	queues := make([]gin.H, 0, len(names))
	for _, name := range names {
		q, err := h.inspector.GetQueueInfo(name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read job queue " + name})
			return
		}
		queues = append(queues, gin.H{
			"queue": q.Queue, "size": q.Size, "pending": q.Pending, "active": q.Active,
			"scheduled": q.Scheduled, "retry": q.Retry, "archived": q.Archived, "completed": q.Completed,
			"processed_today": q.Processed, "failed_today": q.Failed,
			"processed_total": q.ProcessedTotal, "failed_total": q.FailedTotal,
			"paused": q.Paused, "latency_seconds": q.Latency.Seconds(),
		})
	}
	c.JSON(http.StatusOK, gin.H{"queues": queues})
}

// ListTasks handles GET /admin/jobs/:queue/tasks?state=retry&page=1&limit=20
// state is one of pending, active, scheduled, retry, archived (failed after
// all retries) or completed; it defaults to archived.
// @Summary List background jobs
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param queue path string true "Queue name"
// @Param state query string false "pending|active|scheduled|retry|archived|completed"
// @Param page query int false "Page number"
// @Param limit query int false "Page size (max 100)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} apperrors.ErrorResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Router /admin/jobs/{queue}/tasks [get]
func (h *JobsHandler) ListTasks(c *gin.Context) {
	queue := c.Param("queue")
	state := c.DefaultQuery("state", "archived")
	page, err1 := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, err2 := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err1 != nil || err2 != nil || page < 1 || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page must be >= 1 and limit between 1 and 100"})
		return
	}
	list := map[string]func(string, ...asynq.ListOption) ([]*asynq.TaskInfo, error){
		"pending":   h.inspector.ListPendingTasks,
		"active":    h.inspector.ListActiveTasks,
		"scheduled": h.inspector.ListScheduledTasks,
		"retry":     h.inspector.ListRetryTasks,
		"archived":  h.inspector.ListArchivedTasks,
		"completed": h.inspector.ListCompletedTasks,
	}[state]
	if list == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state"})
		return
	}
	infos, err := list(queue, asynq.Page(page), asynq.PageSize(limit))
	if err != nil {
		writeJobError(c, err)
		return
	}
	out := make([]gin.H, 0, len(infos))
	for _, info := range infos {
		out = append(out, taskJSON(info))
	}
	c.JSON(http.StatusOK, gin.H{"queue": queue, "state": state, "page": page, "limit": limit, "tasks": out})
}

// GetTask handles GET /admin/jobs/:queue/tasks/:id
// @Summary Background job status
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param queue path string true "Queue name"
// @Param id path string true "Task ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} apperrors.ErrorResponse
// @Router /admin/jobs/{queue}/tasks/{id} [get]
func (h *JobsHandler) GetTask(c *gin.Context) {
	info, err := h.inspector.GetTaskInfo(c.Param("queue"), c.Param("id"))
	if err != nil {
		writeJobError(c, err)
		return
	}
	c.JSON(http.StatusOK, taskJSON(info))
}

// RunTask handles POST /admin/jobs/:queue/tasks/:id/run, re-queueing a
// retrying or archived job immediately.
// @Summary Re-run a background job
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param queue path string true "Queue name"
// @Param id path string true "Task ID"
// @Success 202 {object} map[string]interface{}
// @Failure 404 {object} apperrors.ErrorResponse
// @Failure 409 {object} apperrors.ErrorResponse
// @Router /admin/jobs/{queue}/tasks/{id}/run [post]
func (h *JobsHandler) RunTask(c *gin.Context) {
	info, err := h.inspector.GetTaskInfo(c.Param("queue"), c.Param("id"))
	if err != nil {
		writeJobError(c, err)
		return
	}
	if info.State == asynq.TaskStatePending || info.State == asynq.TaskStateActive {
		c.JSON(http.StatusConflict, gin.H{"error": "job is already " + info.State.String()})
		return
	}
	if err := h.inspector.RunTask(info.Queue, info.ID); err != nil {
		writeJobError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "job queued", "id": c.Param("id")})
}

func writeJobError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, asynq.ErrQueueNotFound), errors.Is(err, asynq.ErrTaskNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job inspector unavailable"})
	}
}

func taskJSON(info *asynq.TaskInfo) gin.H {
	return gin.H{
		"id": info.ID, "queue": info.Queue, "type": info.Type, "state": info.State.String(),
		"max_retry": info.MaxRetry, "retried": info.Retried, "last_error": info.LastErr,
		"last_failed_at": optionalTime(info.LastFailedAt), "next_process_at": optionalTime(info.NextProcessAt),
		"completed_at": optionalTime(info.CompletedAt),
	}
}

func optionalTime(t time.Time) interface{} {
	if t.IsZero() {
		return nil
	}
	return t
}

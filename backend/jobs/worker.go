package jobs

import (
	"context"
	"errors"
	"log"
	"math"
	"time"

	"github.com/hibiken/asynq"
	"github.com/parkerwinner/kor-AssetForge/config"
	"github.com/parkerwinner/kor-AssetForge/jobs/tasks"
	"github.com/parkerwinner/kor-AssetForge/metrics"
	"github.com/redis/go-redis/v9"
)

// Worker processes background jobs from Redis (see docs/BACKGROUND_JOBS.md).
type Worker struct {
	Client    *asynq.Client
	Inspector *asynq.Inspector
	server    *asynq.Server
	mux       *asynq.ServeMux
}

// NewWorker builds a worker on an existing Redis client. Asynq does not close
// the client; the caller keeps ownership of it.
func NewWorker(rdb *redis.Client) *Worker {
	mux := asynq.NewServeMux()
	mux.Use(instrument)
	return &Worker{
		Client:    asynq.NewClientFromRedisClient(rdb),
		Inspector: asynq.NewInspectorFromRedisClient(rdb),
		mux:       mux,
		server: asynq.NewServerFromRedisClient(rdb, asynq.Config{
			Concurrency:    config.EnvIntOrDefault("JOB_WORKER_CONCURRENCY", 10),
			Queues:         map[string]int{tasks.QueueCritical: 6, tasks.QueueDefault: 3},
			RetryDelayFunc: RetryDelay,
			ErrorHandler:   asynq.ErrorHandlerFunc(reportFailure),
		}),
	}
}

// Handle registers the handler for a task type. Call before Start.
func (w *Worker) Handle(taskType string, h asynq.HandlerFunc) {
	w.mux.Handle(taskType, h)
}

// Start begins processing in the background.
func (w *Worker) Start() error {
	return w.server.Start(w.mux)
}

// Shutdown stops fetching new jobs and waits for in-flight ones.
func (w *Worker) Shutdown() {
	w.server.Shutdown()
}

// RetryDelay is exponential backoff: 10s, 20s, 40s ... capped at 30 minutes.
func RetryDelay(n int, _ error, _ *asynq.Task) time.Duration {
	const base, max = 10 * time.Second, 30 * time.Minute
	d := time.Duration(math.Pow(2, float64(n))) * base
	if d <= 0 || d > max {
		return max
	}
	return d
}

func instrument(next asynq.Handler) asynq.Handler {
	return asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
		start := time.Now()
		err := RunTraced(ctx, t.Type(), func(ctx context.Context) error {
			return next.ProcessTask(ctx, t)
		})
		metrics.JobDuration.WithLabelValues(t.Type()).Observe(time.Since(start).Seconds())
		status := "succeeded"
		if err != nil {
			status = "failed"
		}
		metrics.JobsProcessed.WithLabelValues(t.Type(), status).Inc()
		return err
	})
}

func reportFailure(ctx context.Context, t *asynq.Task, err error) {
	retried, _ := asynq.GetRetryCount(ctx)
	maxRetry, _ := asynq.GetMaxRetry(ctx)
	if retried >= maxRetry || errors.Is(err, asynq.SkipRetry) {
		metrics.JobsExhausted.WithLabelValues(t.Type()).Inc()
		log.Printf("[jobs] job archived type=%s retries=%d err=%v", t.Type(), retried, err)
	}
}

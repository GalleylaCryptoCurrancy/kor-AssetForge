package jobs

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/hibiken/asynq"
	"github.com/parkerwinner/kor-AssetForge/jobs/tasks"
	"github.com/parkerwinner/kor-AssetForge/metrics"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestRetryDelayIsExponentialAndCapped(t *testing.T) {
	require.Equal(t, 10*time.Second, RetryDelay(0, nil, nil))
	require.Equal(t, 20*time.Second, RetryDelay(1, nil, nil))
	require.Equal(t, 80*time.Second, RetryDelay(3, nil, nil))
	require.Equal(t, 30*time.Minute, RetryDelay(10, nil, nil))
	require.Equal(t, 30*time.Minute, RetryDelay(200, nil, nil))
}

func TestInstrumentRecordsOutcome(t *testing.T) {
	const typ = "test:instrument"
	ok := testutil.ToFloat64(metrics.JobsProcessed.WithLabelValues(typ, "succeeded"))
	failed := testutil.ToFloat64(metrics.JobsProcessed.WithLabelValues(typ, "failed"))

	pass := instrument(asynq.HandlerFunc(func(context.Context, *asynq.Task) error { return nil }))
	require.NoError(t, pass.ProcessTask(context.Background(), asynq.NewTask(typ, nil)))
	fail := instrument(asynq.HandlerFunc(func(context.Context, *asynq.Task) error { return errors.New("boom") }))
	require.ErrorContains(t, fail.ProcessTask(context.Background(), asynq.NewTask(typ, nil)), "boom")

	require.Equal(t, ok+1, testutil.ToFloat64(metrics.JobsProcessed.WithLabelValues(typ, "succeeded")))
	require.Equal(t, failed+1, testutil.ToFloat64(metrics.JobsProcessed.WithLabelValues(typ, "failed")))
}

func TestReportFailureCountsSkipRetryAsExhausted(t *testing.T) {
	const typ = "test:exhausted"
	before := testutil.ToFloat64(metrics.JobsExhausted.WithLabelValues(typ))
	reportFailure(context.Background(), asynq.NewTask(typ, nil), asynq.SkipRetry)
	require.Equal(t, before+1, testutil.ToFloat64(metrics.JobsExhausted.WithLabelValues(typ)))
}

// End-to-end through Redis: a job enqueued by the client is processed by the
// worker, and a job that fails with no retries left is archived and visible
// to the inspector.
func TestWorkerProcessesAndArchivesJobs(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { rdb.Close() })

	w := NewWorker(rdb)
	done := make(chan string, 1)
	w.Handle("test:ok", func(_ context.Context, t *asynq.Task) error {
		done <- string(t.Payload())
		return nil
	})
	w.Handle("test:fail", func(context.Context, *asynq.Task) error { return errors.New("always fails") })
	require.NoError(t, w.Start())
	t.Cleanup(w.Shutdown)

	_, err := w.Client.Enqueue(asynq.NewTask("test:ok", []byte("hello")), asynq.Queue(tasks.QueueDefault))
	require.NoError(t, err)
	select {
	case got := <-done:
		require.Equal(t, "hello", got)
	case <-time.After(10 * time.Second):
		t.Fatal("job was not processed")
	}

	info, err := w.Client.Enqueue(asynq.NewTask("test:fail", nil), asynq.Queue(tasks.QueueDefault), asynq.MaxRetry(0))
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		got, err := w.Inspector.GetTaskInfo(tasks.QueueDefault, info.ID)
		return err == nil && got.State == asynq.TaskStateArchived && strings.Contains(got.LastErr, "always fails")
	}, 10*time.Second, 100*time.Millisecond)
}

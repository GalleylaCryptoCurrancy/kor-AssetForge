package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Background job instrumentation; alerts live in monitoring/alerts.yml.
var (
	JobsProcessed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "background_jobs_processed_total",
		Help: "Background job attempts by task type and outcome (succeeded, failed).",
	}, []string{"task_type", "status"})

	JobsExhausted = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "background_jobs_exhausted_total",
		Help: "Background jobs that failed their final retry and were archived.",
	}, []string{"task_type"})

	JobDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "background_job_duration_seconds",
		Help:    "Background job processing time.",
		Buckets: prometheus.DefBuckets,
	}, []string{"task_type"})
)

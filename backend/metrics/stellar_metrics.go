// Package metrics exposes Horizon retry and circuit-breaker instrumentation (#475).
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Horizon circuit breaker states as reported by HorizonCircuitBreakerState.
const (
	HorizonCircuitClosed   = 0
	HorizonCircuitHalfOpen = 1
	HorizonCircuitOpen     = 2
)

var (
	// HorizonRequestsTotal counts logical Horizon requests (after retries) by
	// final outcome: success, client_error, server_error, network_error,
	// circuit_open or canceled.
	HorizonRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stellar_horizon_requests_total",
		Help: "Horizon requests by final outcome after retries.",
	}, []string{"outcome"})

	// HorizonRetriesTotal counts individual retry attempts by the reason the
	// previous attempt failed (server_error or network_error).
	HorizonRetriesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stellar_horizon_retries_total",
		Help: "Horizon retry attempts by reason.",
	}, []string{"reason"})

	// HorizonRetriesExhaustedTotal counts requests that still failed after the
	// configured number of retries.
	HorizonRetriesExhaustedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stellar_horizon_retries_exhausted_total",
		Help: "Horizon requests that failed after all retry attempts, by reason.",
	}, []string{"reason"})

	// HorizonCircuitBreakerState is 0 (closed), 1 (half-open) or 2 (open).
	HorizonCircuitBreakerState = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "stellar_horizon_circuit_breaker_state",
		Help: "Horizon circuit breaker state (0 closed, 1 half-open, 2 open).",
	})

	// HorizonCircuitBreakerTransitionsTotal counts breaker state changes.
	HorizonCircuitBreakerTransitionsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stellar_horizon_circuit_breaker_transitions_total",
		Help: "Horizon circuit breaker state transitions by destination state.",
	}, []string{"to_state"})
)

// RecordHorizonRequest records the final outcome of one Horizon request.
func RecordHorizonRequest(outcome string) {
	HorizonRequestsTotal.WithLabelValues(normalizeLabel(outcome, "unknown")).Inc()
}

// RecordHorizonRetry records one retry attempt.
func RecordHorizonRetry(reason string) {
	HorizonRetriesTotal.WithLabelValues(normalizeLabel(reason, "unknown")).Inc()
}

// RecordHorizonRetriesExhausted records a request that ran out of retries.
func RecordHorizonRetriesExhausted(reason string) {
	HorizonRetriesExhaustedTotal.WithLabelValues(normalizeLabel(reason, "unknown")).Inc()
}

// SetHorizonCircuitState records a circuit breaker transition.
func SetHorizonCircuitState(state int, name string) {
	HorizonCircuitBreakerState.Set(float64(state))
	HorizonCircuitBreakerTransitionsTotal.WithLabelValues(normalizeLabel(name, "unknown")).Inc()
}

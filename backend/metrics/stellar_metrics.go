package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Horizon retry metrics for issue #475. Operation-level Stellar metrics live
// in metrics.go; these families count retry attempts and circuit-breaker
// openings so Horizon flakiness is visible on /metrics before it becomes
// user-facing failures. Both are exported on /metrics like the other
// families in this package.
var (
	// StellarHorizonRetriesTotal counts Horizon retry attempts by reason
	// (status_429, status_5xx, network_error).
	StellarHorizonRetriesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stellar_horizon_retries_total",
		Help: "Total Stellar Horizon retry attempts by reason.",
	}, []string{"reason"})

	// StellarHorizonCircuitOpenTotal counts Horizon circuit-breaker openings.
	StellarHorizonCircuitOpenTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "stellar_horizon_circuit_open_total",
		Help: "Total times the Stellar Horizon circuit breaker opened.",
	})
)

// RecordStellarRetry counts one Horizon retry attempt. The reason label is
// restricted to a fixed allowlist to keep label cardinality bounded.
func RecordStellarRetry(reason string) {
	switch reason {
	case "status_429", "status_5xx", "network_error":
	default:
		reason = "network_error"
	}
	StellarHorizonRetriesTotal.WithLabelValues(reason).Inc()
}

// RecordStellarCircuitOpen counts one Horizon circuit-breaker opening.
func RecordStellarCircuitOpen() {
	StellarHorizonCircuitOpenTotal.Inc()
}

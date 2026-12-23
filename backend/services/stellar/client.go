package stellar

import (
	"net/http"
	"time"

	"github.com/stellar/go/clients/horizonclient"

	"github.com/parkerwinner/kor-AssetForge/metrics"
)

// Horizon client construction with retry logic (#475).
//
// Previously the backend used horizonclient.DefaultTestNetClient (or a bare
// horizonclient.Client with no HTTP client), so a single transient Horizon
// failure - a 5xx, a 429, or a network timeout - failed the whole operation.
// NewHorizonClient keeps the same endpoint behaviour but routes requests
// through RetryTransport: 3 retries with 1s/2s/4s exponential backoff for
// transient failures of idempotent reads, a circuit breaker, per-retry
// logging, and Prometheus counters (stellar_horizon_retries_total,
// stellar_horizon_circuit_open_total).

// DefaultHorizonURL is the public testnet Horizon endpoint, matching
// horizonclient.DefaultTestNetClient.
const DefaultHorizonURL = "https://horizon-testnet.stellar.org/"

// horizonHTTPTimeout bounds one logical Horizon request including retries
// and backoff waits. It matches horizonclient.HorizonTimeout (60s).
const horizonHTTPTimeout = 60 * time.Second

// NewHorizonHTTPClient returns an http.Client whose transport retries
// transient Horizon failures per cfg and records retry metrics.
func NewHorizonHTTPClient(cfg RetryConfig) *http.Client {
	onRetry := cfg.OnRetry
	cfg.OnRetry = func(event RetryEvent) {
		metrics.RecordStellarRetry(event.Reason)
		if onRetry != nil {
			onRetry(event)
		}
	}
	onCircuitOpen := cfg.OnCircuitOpen
	cfg.OnCircuitOpen = func() {
		metrics.RecordStellarCircuitOpen()
		if onCircuitOpen != nil {
			onCircuitOpen()
		}
	}
	return &http.Client{
		Transport: NewRetryTransport(http.DefaultTransport, cfg),
		Timeout:   horizonHTTPTimeout,
	}
}

// NewHorizonClient returns a Horizon client for horizonURL (empty means the
// public testnet endpoint, as before) with retry logic configured by cfg.
// Share the returned client so the circuit breaker sees all Horizon traffic.
func NewHorizonClient(horizonURL string, cfg RetryConfig) *horizonclient.Client {
	if horizonURL == "" {
		horizonURL = DefaultHorizonURL
	}
	return &horizonclient.Client{
		HorizonURL: horizonURL,
		HTTP:       NewHorizonHTTPClient(cfg),
	}
}

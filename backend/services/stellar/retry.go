package stellar

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Retry logic for Horizon API calls (#475).
//
// Horizon reads are plain HTTP GETs, so transient failures (5xx, 429 rate
// limiting, and network errors such as timeouts or connection resets) can be
// retried safely. Client errors (other 4xx) are permanent and are returned
// immediately. Only idempotent methods (GET/HEAD) are retried: retrying a
// transaction submission (POST) could resubmit an envelope whose first
// attempt actually reached Horizon, so POSTs always make a single attempt.
//
// The implementation uses only the standard library on purpose: the policy is
// small (bounded attempts, exponential backoff, circuit breaker) and adding a
// backoff dependency would grow go.mod/go.sum for no behavioural gain.

// ErrCircuitOpen is returned without touching the network while the Horizon
// circuit breaker is open.
var ErrCircuitOpen = errors.New("stellar horizon circuit breaker is open")

const (
	defaultMaxRetries              = 3
	defaultBaseBackoff             = time.Second
	defaultMaxBackoff              = 30 * time.Second
	defaultCircuitFailureThreshold = 5
	defaultCircuitOpenDuration     = 30 * time.Second

	// maxAllowedRetries caps HORIZON_MAX_RETRIES so a misconfiguration cannot
	// turn a Horizon outage into a retry storm.
	maxAllowedRetries = 10
)

// Retry reasons, also used as bounded Prometheus label values.
const (
	RetryReasonStatus429    = "status_429"
	RetryReasonStatus5xx    = "status_5xx"
	RetryReasonNetworkError = "network_error"
)

// RetryEvent describes one scheduled retry. It is passed to RetryConfig.OnRetry
// (used for Prometheus metrics) after the failed attempt and before sleeping.
type RetryEvent struct {
	Attempt    int // 1-based retry number (1 = first retry)
	Method     string
	Host       string
	Path       string // path only; the query string is never logged
	StatusCode int    // 0 for network errors
	Err        error  // nil for HTTP status failures
	Wait       time.Duration
	Reason     string // one of the RetryReason* constants
}

// RetryConfig controls Horizon retry and circuit-breaker behaviour.
// The zero value is valid: backoff/breaker fields fall back to the defaults
// below, while MaxRetries=0 disables retries (breaker still applies).
// Use DefaultRetryConfig or RetryConfigFromEnv for the #475 policy.
type RetryConfig struct {
	// MaxRetries is the number of retries after the first attempt.
	// Default policy: 3 (waits of 1s, 2s, 4s with the default base backoff).
	MaxRetries int
	// BaseBackoff is the wait before the first retry; it doubles each retry.
	BaseBackoff time.Duration
	// MaxBackoff caps any single wait, including a Retry-After header.
	MaxBackoff time.Duration
	// CircuitFailureThreshold is the number of consecutive logical requests
	// that must fail transiently before the breaker opens. Negative disables
	// the breaker.
	CircuitFailureThreshold int
	// CircuitOpenDuration is how long the breaker stays open before a single
	// half-open probe request is allowed through.
	CircuitOpenDuration time.Duration

	// OnRetry, if set, is called before each retry sleep.
	OnRetry func(RetryEvent)
	// OnCircuitOpen, if set, is called when the breaker transitions to open.
	OnCircuitOpen func()
	// Logger receives one line per retry. Nil uses the standard logger.
	Logger *log.Logger

	// sleep and now are test seams; nil uses the real clock/timer.
	sleep func(ctx context.Context, d time.Duration) error
	now   func() time.Time
}

// DefaultRetryConfig returns the #475 policy: 3 retries with 1s/2s/4s
// exponential backoff and a circuit breaker opening after 5 consecutive
// transient failures for 30s.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:              defaultMaxRetries,
		BaseBackoff:             defaultBaseBackoff,
		MaxBackoff:              defaultMaxBackoff,
		CircuitFailureThreshold: defaultCircuitFailureThreshold,
		CircuitOpenDuration:     defaultCircuitOpenDuration,
	}
}

// RetryConfigFromEnv returns DefaultRetryConfig overridden by:
//
//	HORIZON_MAX_RETRIES                integer, clamped to [0, 10]
//	HORIZON_RETRY_BACKOFF              duration ("1s") or plain seconds ("1")
//	HORIZON_RETRY_MAX_BACKOFF          duration or plain seconds
//	HORIZON_CIRCUIT_FAILURE_THRESHOLD  integer; negative disables the breaker
//	HORIZON_CIRCUIT_OPEN_DURATION      duration or plain seconds
//
// Unparseable values keep the default instead of failing startup.
func RetryConfigFromEnv() RetryConfig {
	cfg := DefaultRetryConfig()
	if v := os.Getenv("HORIZON_MAX_RETRIES"); v != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			cfg.MaxRetries = n
		}
	}
	if d, ok := parseEnvDuration(os.Getenv("HORIZON_RETRY_BACKOFF")); ok {
		cfg.BaseBackoff = d
	}
	if d, ok := parseEnvDuration(os.Getenv("HORIZON_RETRY_MAX_BACKOFF")); ok {
		cfg.MaxBackoff = d
	}
	if v := os.Getenv("HORIZON_CIRCUIT_FAILURE_THRESHOLD"); v != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			cfg.CircuitFailureThreshold = n
		}
	}
	if d, ok := parseEnvDuration(os.Getenv("HORIZON_CIRCUIT_OPEN_DURATION")); ok {
		cfg.CircuitOpenDuration = d
	}
	return cfg.normalized()
}

func parseEnvDuration(v string) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	if d, err := time.ParseDuration(v); err == nil {
		return d, d > 0
	}
	if secs, err := strconv.ParseFloat(v, 64); err == nil && secs > 0 {
		return time.Duration(secs * float64(time.Second)), true
	}
	return 0, false
}

// normalized fills defaults and clamps unsafe values.
func (c RetryConfig) normalized() RetryConfig {
	if c.MaxRetries < 0 {
		c.MaxRetries = 0
	}
	if c.MaxRetries > maxAllowedRetries {
		c.MaxRetries = maxAllowedRetries
	}
	if c.BaseBackoff <= 0 {
		c.BaseBackoff = defaultBaseBackoff
	}
	if c.MaxBackoff <= 0 {
		c.MaxBackoff = defaultMaxBackoff
	}
	if c.MaxBackoff < c.BaseBackoff {
		c.MaxBackoff = c.BaseBackoff
	}
	if c.CircuitFailureThreshold == 0 {
		c.CircuitFailureThreshold = defaultCircuitFailureThreshold
	}
	if c.CircuitOpenDuration <= 0 {
		c.CircuitOpenDuration = defaultCircuitOpenDuration
	}
	return c
}

// IsRetryableStatus reports whether an HTTP status is transient for Horizon:
// 429 (rate limited) and 5xx (server-side) are retried; every other 4xx is a
// permanent client error and is not.
func IsRetryableStatus(statusCode int) bool {
	return statusCode == http.StatusTooManyRequests || statusCode >= 500
}

func retryReason(statusCode int) string {
	switch {
	case statusCode == http.StatusTooManyRequests:
		return RetryReasonStatus429
	case statusCode >= 500:
		return RetryReasonStatus5xx
	default:
		return RetryReasonNetworkError
	}
}

// backoffFor returns the wait before retry attempt (0-based):
// BaseBackoff, 2*BaseBackoff, 4*BaseBackoff, ... capped at MaxBackoff.
func (c RetryConfig) backoffFor(attempt int) time.Duration {
	wait := c.BaseBackoff
	for i := 0; i < attempt; i++ {
		wait *= 2
		if wait >= c.MaxBackoff || wait <= 0 { // cap, and guard overflow
			return c.MaxBackoff
		}
	}
	if wait > c.MaxBackoff {
		return c.MaxBackoff
	}
	return wait
}

// parseRetryAfter reads a Retry-After header (delta-seconds or HTTP-date).
func parseRetryAfter(resp *http.Response, now time.Time) (time.Duration, bool) {
	if resp == nil {
		return 0, false
	}
	v := strings.TrimSpace(resp.Header.Get("Retry-After"))
	if v == "" {
		return 0, false
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0, false
		}
		return time.Duration(secs) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := t.Sub(now); d > 0 {
			return d, true
		}
		return 0, true
	}
	return 0, false
}

// isPermanentNetworkError reports errors retrying cannot fix (TLS trust
// failures). Timeouts, resets and DNS failures are treated as transient.
func isPermanentNetworkError(err error) bool {
	var certInvalid x509.CertificateInvalidError
	var unknownAuthority x509.UnknownAuthorityError
	var hostnameErr x509.HostnameError
	return errors.As(err, &certInvalid) ||
		errors.As(err, &unknownAuthority) ||
		errors.As(err, &hostnameErr)
}

// circuitBreaker stops requests to a Horizon instance that keeps failing
// transiently, then allows one half-open probe after the open duration.
type circuitBreaker struct {
	mu            sync.Mutex
	threshold     int
	openDuration  time.Duration
	now           func() time.Time
	failures      int
	openUntil     time.Time
	probeInFlight bool
}

func newCircuitBreaker(cfg RetryConfig) *circuitBreaker {
	now := cfg.now
	if now == nil {
		now = time.Now
	}
	return &circuitBreaker{
		threshold:    cfg.CircuitFailureThreshold,
		openDuration: cfg.CircuitOpenDuration,
		now:          now,
	}
}

// allow reports whether a request may proceed. While open (or while the
// single half-open probe is in flight) it returns ErrCircuitOpen.
func (b *circuitBreaker) allow() error {
	if b.threshold < 0 {
		return nil // breaker disabled
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failures < b.threshold {
		return nil
	}
	if b.now().Before(b.openUntil) {
		return ErrCircuitOpen
	}
	// Open duration elapsed: half-open, one probe at a time.
	if b.probeInFlight {
		return ErrCircuitOpen
	}
	b.probeInFlight = true
	return nil
}

// recordReachable closes the breaker: Horizon answered (even with a 4xx), so
// it is not down.
func (b *circuitBreaker) recordReachable() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures = 0
	b.openUntil = time.Time{}
	b.probeInFlight = false
}

// recordFailure counts one logical request that failed transiently after all
// retries. It reports whether this failure (re)opened the breaker.
func (b *circuitBreaker) recordFailure() bool {
	if b.threshold < 0 {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures++
	b.probeInFlight = false
	if b.failures >= b.threshold {
		b.openUntil = b.now().Add(b.openDuration)
		return true
	}
	return false
}

// releaseProbe frees the half-open probe slot without counting a failure
// (e.g. the caller cancelled its context).
func (b *circuitBreaker) releaseProbe() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.probeInFlight = false
}

// RetryTransport is an http.RoundTripper adding bounded exponential-backoff
// retries and a circuit breaker around a base transport. It is safe for
// concurrent use; share one instance (via one http.Client) so the breaker
// sees all Horizon traffic.
type RetryTransport struct {
	Base   http.RoundTripper
	Config RetryConfig

	breaker *circuitBreaker
}

// NewRetryTransport wraps base (nil means http.DefaultTransport).
func NewRetryTransport(base http.RoundTripper, cfg RetryConfig) *RetryTransport {
	if base == nil {
		base = http.DefaultTransport
	}
	cfg = cfg.normalized()
	return &RetryTransport{
		Base:    base,
		Config:  cfg,
		breaker: newCircuitBreaker(cfg),
	}
}

func (t *RetryTransport) logger() *log.Logger {
	if t.Config.Logger != nil {
		return t.Config.Logger
	}
	return log.Default()
}

func (t *RetryTransport) sleep(ctx context.Context, d time.Duration) error {
	if t.Config.sleep != nil {
		return t.Config.sleep(ctx, d)
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (t *RetryTransport) now() time.Time {
	if t.Config.now != nil {
		return t.Config.now()
	}
	return time.Now()
}

// RoundTrip executes the request, retrying transient failures of idempotent
// (GET/HEAD) requests up to Config.MaxRetries times. The final response or
// error is returned untouched, so callers keep Horizon's problem details.
func (t *RetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.breaker.allow(); err != nil {
		return nil, err
	}

	cfg := t.Config
	idempotent := req.Method == http.MethodGet || req.Method == http.MethodHead
	replayable := req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
	maxAttempts := 1
	if idempotent && replayable {
		maxAttempts += cfg.MaxRetries
	}

	for attempt := 0; ; attempt++ {
		attemptReq := req.Clone(req.Context())
		if req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				t.breaker.releaseProbe()
				return nil, fmt.Errorf("replay horizon request body: %w", err)
			}
			attemptReq.Body = body
		}

		resp, err := t.Base.RoundTrip(attemptReq)

		if err == nil && !IsRetryableStatus(resp.StatusCode) {
			t.breaker.recordReachable()
			return resp, nil
		}
		if err != nil && (req.Context().Err() != nil || isPermanentNetworkError(err)) {
			// Caller cancelled/timed out, or retrying cannot fix this.
			t.breaker.releaseProbe()
			return resp, err
		}

		if attempt >= maxAttempts-1 {
			if t.breaker.recordFailure() && cfg.OnCircuitOpen != nil {
				cfg.OnCircuitOpen()
			}
			return resp, err
		}

		wait := cfg.backoffFor(attempt)
		if retryAfter, ok := parseRetryAfter(resp, t.now()); ok && retryAfter > wait {
			wait = retryAfter
			if wait > cfg.MaxBackoff {
				wait = cfg.MaxBackoff
			}
		}

		statusCode := 0
		if resp != nil {
			statusCode = resp.StatusCode
			// Drain (bounded) and close so the connection can be reused.
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
		}

		event := RetryEvent{
			Attempt:    attempt + 1,
			Method:     req.Method,
			Host:       req.URL.Host,
			Path:       req.URL.Path,
			StatusCode: statusCode,
			Err:        err,
			Wait:       wait,
			Reason:     retryReason(statusCode),
		}
		if cfg.OnRetry != nil {
			cfg.OnRetry(event)
		}
		if err != nil {
			t.logger().Printf("stellar horizon retry %d/%d: %s %s%s network error: %v; waiting %s",
				event.Attempt, cfg.MaxRetries, event.Method, event.Host, event.Path, err, wait)
		} else {
			t.logger().Printf("stellar horizon retry %d/%d: %s %s%s returned %d; waiting %s",
				event.Attempt, cfg.MaxRetries, event.Method, event.Host, event.Path, statusCode, wait)
		}

		if sleepErr := t.sleep(req.Context(), wait); sleepErr != nil {
			t.breaker.releaseProbe()
			return nil, sleepErr
		}
	}
}

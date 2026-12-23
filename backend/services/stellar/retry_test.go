package stellar

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// scriptedTransport returns queued responses/errors and counts calls.
type scriptedTransport struct {
	mu     sync.Mutex
	steps  []func(req *http.Request) (*http.Response, error)
	calls  int
	closed int
}

func (s *scriptedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if len(s.steps) == 0 {
		return statusResponse(http.StatusOK, "ok", s), nil
	}
	step := s.steps[0]
	s.steps = s.steps[1:]
	return step(req)
}

type trackingBody struct {
	io.Reader
	onClose func()
}

func (b *trackingBody) Close() error {
	if b.onClose != nil {
		b.onClose()
	}
	return nil
}

func statusResponse(code int, body string, s *scriptedTransport) *http.Response {
	return &http.Response{
		StatusCode: code,
		Header:     make(http.Header),
		Body: &trackingBody{
			Reader: strings.NewReader(body),
			onClose: func() {
				if s != nil {
					s.closed++
				}
			},
		},
	}
}

func respond(code int) func(req *http.Request) (*http.Response, error) {
	return func(req *http.Request) (*http.Response, error) {
		return statusResponse(code, http.StatusText(code), nil), nil
	}
}

func failWith(err error) func(req *http.Request) (*http.Response, error) {
	return func(req *http.Request) (*http.Response, error) { return nil, err }
}

// testConfig records backoff waits instead of sleeping.
func testConfig(waits *[]time.Duration) RetryConfig {
	cfg := DefaultRetryConfig()
	cfg.Logger = log.New(io.Discard, "", 0)
	cfg.sleep = func(ctx context.Context, d time.Duration) error {
		*waits = append(*waits, d)
		return nil
	}
	return cfg
}

func getRequest(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet,
		"https://horizon-testnet.stellar.org/accounts/GABC", nil)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func TestRetrySucceedsAfterTransient5xx(t *testing.T) {
	base := &scriptedTransport{steps: []func(*http.Request) (*http.Response, error){
		respond(http.StatusInternalServerError),
		respond(http.StatusBadGateway),
		respond(http.StatusOK),
	}}
	var waits []time.Duration
	var events []RetryEvent
	cfg := testConfig(&waits)
	cfg.OnRetry = func(e RetryEvent) { events = append(events, e) }

	resp, err := NewRetryTransport(base, cfg).RoundTrip(getRequest(t))
	if err != nil {
		t.Fatalf("RoundTrip error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if base.calls != 3 {
		t.Fatalf("calls = %d, want 3 (1 attempt + 2 retries)", base.calls)
	}
	if len(waits) != 2 || waits[0] != time.Second || waits[1] != 2*time.Second {
		t.Fatalf("waits = %v, want [1s 2s]", waits)
	}
	if len(events) != 2 || events[0].Reason != RetryReasonStatus5xx {
		t.Fatalf("events = %+v, want 2 status_5xx retries", events)
	}
}

func TestRetryExhaustsWithExponentialBackoff(t *testing.T) {
	netErr := errors.New("connection reset by peer")
	base := &scriptedTransport{steps: []func(*http.Request) (*http.Response, error){
		failWith(netErr), failWith(netErr), failWith(netErr), failWith(netErr),
	}}
	var waits []time.Duration
	_, err := NewRetryTransport(base, testConfig(&waits)).RoundTrip(getRequest(t))
	if !errors.Is(err, netErr) {
		t.Fatalf("err = %v, want last network error", err)
	}
	if base.calls != 4 {
		t.Fatalf("calls = %d, want 4 (1 attempt + 3 retries)", base.calls)
	}
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}
	if len(waits) != len(want) {
		t.Fatalf("waits = %v, want %v", waits, want)
	}
	for i := range want {
		if waits[i] != want[i] {
			t.Fatalf("waits = %v, want %v (1s, 2s, 4s)", waits, want)
		}
	}
}

func TestRetryReturnsLast5xxResponse(t *testing.T) {
	base := &scriptedTransport{steps: []func(*http.Request) (*http.Response, error){
		respond(http.StatusServiceUnavailable),
		respond(http.StatusServiceUnavailable),
		respond(http.StatusServiceUnavailable),
		respond(http.StatusServiceUnavailable),
	}}
	var waits []time.Duration
	resp, err := NewRetryTransport(base, testConfig(&waits)).RoundTrip(getRequest(t))
	if err != nil {
		t.Fatalf("RoundTrip error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want final 503 preserved for caller", resp.StatusCode)
	}
	if base.calls != 4 {
		t.Fatalf("calls = %d, want 4", base.calls)
	}
}

func TestClientErrorsAreNotRetried(t *testing.T) {
	for _, code := range []int{400, 401, 403, 404, 422} {
		base := &scriptedTransport{steps: []func(*http.Request) (*http.Response, error){
			respond(code), respond(http.StatusOK),
		}}
		var waits []time.Duration
		resp, err := NewRetryTransport(base, testConfig(&waits)).RoundTrip(getRequest(t))
		if err != nil {
			t.Fatalf("status %d: error %v", code, err)
		}
		resp.Body.Close()
		if resp.StatusCode != code || base.calls != 1 || len(waits) != 0 {
			t.Fatalf("status %d: got status=%d calls=%d waits=%v, want no retry",
				code, resp.StatusCode, base.calls, waits)
		}
	}
}

func TestRateLimit429IsRetriedAndHonoursRetryAfter(t *testing.T) {
	base := &scriptedTransport{steps: []func(*http.Request) (*http.Response, error){
		func(req *http.Request) (*http.Response, error) {
			resp := statusResponse(http.StatusTooManyRequests, "slow down", nil)
			resp.Header.Set("Retry-After", "7")
			return resp, nil
		},
		respond(http.StatusOK),
	}}
	var waits []time.Duration
	var events []RetryEvent
	cfg := testConfig(&waits)
	cfg.OnRetry = func(e RetryEvent) { events = append(events, e) }
	resp, err := NewRetryTransport(base, cfg).RoundTrip(getRequest(t))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || base.calls != 2 {
		t.Fatalf("status=%d calls=%d, want 200 after 1 retry", resp.StatusCode, base.calls)
	}
	if len(waits) != 1 || waits[0] != 7*time.Second {
		t.Fatalf("waits = %v, want [7s] from Retry-After", waits)
	}
	if len(events) != 1 || events[0].Reason != RetryReasonStatus429 {
		t.Fatalf("events = %+v, want one status_429 retry", events)
	}
}

func TestNonIdempotentPostIsNotRetried(t *testing.T) {
	base := &scriptedTransport{steps: []func(*http.Request) (*http.Response, error){
		respond(http.StatusInternalServerError), respond(http.StatusOK),
	}}
	var waits []time.Duration
	req, err := http.NewRequest(http.MethodPost,
		"https://horizon-testnet.stellar.org/transactions",
		strings.NewReader("tx=AAAA"))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := NewRetryTransport(base, testConfig(&waits)).RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if base.calls != 1 || len(waits) != 0 {
		t.Fatalf("calls=%d waits=%v, want single POST attempt (no resubmission risk)",
			base.calls, waits)
	}
}

func TestContextCancelDuringBackoffStopsRetry(t *testing.T) {
	base := &scriptedTransport{steps: []func(*http.Request) (*http.Response, error){
		respond(http.StatusInternalServerError), respond(http.StatusOK),
	}}
	cfg := DefaultRetryConfig()
	cfg.Logger = log.New(io.Discard, "", 0)
	cfg.sleep = func(ctx context.Context, d time.Duration) error {
		return ctx.Err()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := getRequest(t).WithContext(ctx)
	_, err := NewRetryTransport(base, cfg).RoundTrip(req)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if base.calls != 1 {
		t.Fatalf("calls = %d, want 1 (no retry after cancel)", base.calls)
	}
}

func TestCircuitBreakerOpensAndHalfOpenProbeCloses(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	base := &scriptedTransport{steps: []func(*http.Request) (*http.Response, error){
		respond(http.StatusServiceUnavailable),
		respond(http.StatusServiceUnavailable),
		respond(http.StatusOK),
	}}
	var waits []time.Duration
	cfg := testConfig(&waits)
	cfg.MaxRetries = 0
	cfg.CircuitFailureThreshold = 2
	cfg.CircuitOpenDuration = 30 * time.Second
	cfg.now = func() time.Time { return now }
	opened := 0
	cfg.OnCircuitOpen = func() { opened++ }
	transport := NewRetryTransport(base, cfg)

	for i := 0; i < 2; i++ {
		resp, err := transport.RoundTrip(getRequest(t))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	if opened != 1 {
		t.Fatalf("circuit opened %d times, want 1", opened)
	}

	// Open: fast-fail without touching the network.
	if _, err := transport.RoundTrip(getRequest(t)); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("err = %v, want ErrCircuitOpen", err)
	}
	if base.calls != 2 {
		t.Fatalf("calls = %d, want 2 (open breaker must not call Horizon)", base.calls)
	}

	// After the open duration a probe is allowed; success closes the breaker.
	now = now.Add(31 * time.Second)
	resp, err := transport.RoundTrip(getRequest(t))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("probe status = %d, want 200", resp.StatusCode)
	}
	resp, err = transport.RoundTrip(getRequest(t))
	if err != nil {
		t.Fatalf("request after successful probe: %v", err)
	}
	resp.Body.Close()
}

func TestRetryConfigFromEnv(t *testing.T) {
	t.Setenv("HORIZON_MAX_RETRIES", "2")
	t.Setenv("HORIZON_RETRY_BACKOFF", "500ms")
	t.Setenv("HORIZON_CIRCUIT_FAILURE_THRESHOLD", "9")
	t.Setenv("HORIZON_CIRCUIT_OPEN_DURATION", "45")
	cfg := RetryConfigFromEnv()
	if cfg.MaxRetries != 2 || cfg.BaseBackoff != 500*time.Millisecond ||
		cfg.CircuitFailureThreshold != 9 || cfg.CircuitOpenDuration != 45*time.Second {
		t.Fatalf("cfg = %+v, want env overrides applied", cfg)
	}

	t.Setenv("HORIZON_MAX_RETRIES", "999")
	t.Setenv("HORIZON_RETRY_BACKOFF", "not-a-duration")
	cfg = RetryConfigFromEnv()
	if cfg.MaxRetries != maxAllowedRetries {
		t.Fatalf("MaxRetries = %d, want clamped to %d", cfg.MaxRetries, maxAllowedRetries)
	}
	if cfg.BaseBackoff != defaultBaseBackoff {
		t.Fatalf("BaseBackoff = %s, want default on invalid value", cfg.BaseBackoff)
	}
}

func TestDefaultRetryConfigMatchesIssuePolicy(t *testing.T) {
	cfg := DefaultRetryConfig()
	if cfg.MaxRetries != 3 {
		t.Fatalf("MaxRetries = %d, want 3", cfg.MaxRetries)
	}
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}
	for attempt, w := range want {
		if got := cfg.normalized().backoffFor(attempt); got != w {
			t.Fatalf("backoffFor(%d) = %s, want %s", attempt, got, w)
		}
	}
	if IsRetryableStatus(404) || !IsRetryableStatus(429) || !IsRetryableStatus(503) {
		t.Fatal("IsRetryableStatus: want 404=false, 429=true, 503=true")
	}
}

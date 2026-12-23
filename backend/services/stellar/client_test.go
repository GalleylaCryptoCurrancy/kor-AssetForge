package stellar

import (
	"net/http"
	"testing"
)

func TestNewHorizonClientDefaultsAndRetryTransport(t *testing.T) {
	client := NewHorizonClient("", DefaultRetryConfig())
	if client.HorizonURL != DefaultHorizonURL {
		t.Fatalf("HorizonURL = %q, want testnet default %q", client.HorizonURL, DefaultHorizonURL)
	}
	httpClient, ok := client.HTTP.(*http.Client)
	if !ok {
		t.Fatalf("HTTP = %T, want *http.Client", client.HTTP)
	}
	if _, ok := httpClient.Transport.(*RetryTransport); !ok {
		t.Fatalf("Transport = %T, want *RetryTransport", httpClient.Transport)
	}
	if httpClient.Timeout != horizonHTTPTimeout {
		t.Fatalf("Timeout = %s, want %s", httpClient.Timeout, horizonHTTPTimeout)
	}

	custom := NewHorizonClient("https://horizon.example.org/", RetryConfigFromEnv())
	if custom.HorizonURL != "https://horizon.example.org/" {
		t.Fatalf("custom HorizonURL = %q, want preserved", custom.HorizonURL)
	}
}

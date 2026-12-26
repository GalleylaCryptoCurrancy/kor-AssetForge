package stellar

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Event is the subset of a Soroban RPC event used by the backend listener.
type Event struct {
	Type        string            `json:"type"`
	Topic       []json.RawMessage `json:"topic"`
	Value       json.RawMessage   `json:"value"`
	Ledger      uint32            `json:"ledger"`
	TxHash      string            `json:"txHash"`
	PagingToken string            `json:"pagingToken"`
}

// EventListener polls Soroban RPC events and forwards them to handlers.
type EventListener struct {
	client  *http.Client
	rpcURL  string
	cursor  string
	handler func(Event) error
}

func NewEventListener(rpcURL, cursor string, handler func(Event) error) *EventListener {
	return &EventListener{
		client:  &http.Client{Timeout: 15 * time.Second},
		rpcURL:  rpcURL,
		cursor:  cursor,
		handler: handler,
	}
}

// Poll fetches one page of events. cursor is updated only after all events in
// the page are handled successfully.
func (l *EventListener) Poll(ctx context.Context) error {
	endpoint, err := url.Parse(l.rpcURL)
	if err != nil {
		return fmt.Errorf("parse Soroban RPC URL: %w", err)
	}
	params := map[string]interface{}{
		"pagination": map[string]int{"limit": 50},
	}
	if l.cursor != "" {
		params["cursor"] = l.cursor
	}
	requestBody, err := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "getEvents",
		"params":  params,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(requestBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := l.client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("Soroban RPC events returned %s", response.Status)
	}

	var rpcResponse struct {
		Result struct {
			Events []Event `json:"events"`
		} `json:"result"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.NewDecoder(response.Body).Decode(&rpcResponse); err != nil {
		return err
	}
	if len(rpcResponse.Error) > 0 {
		return fmt.Errorf("Soroban RPC returned error: %s", rpcResponse.Error)
	}
	for _, event := range rpcResponse.Result.Events {
		if l.handler != nil {
			if err := l.handler(event); err != nil {
				return err
			}
		}
		if event.PagingToken != "" {
			l.cursor = event.PagingToken
		}
	}
	return nil
}

// Cursor returns the last successfully processed paging token.
func (l *EventListener) Cursor() string {
	return l.cursor
}

// PollInterval parses an interval and falls back to 5 seconds.
func PollInterval(value string) time.Duration {
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return 5 * time.Second
	}
	return time.Duration(seconds) * time.Second
}

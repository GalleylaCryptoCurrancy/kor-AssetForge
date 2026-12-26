# WebSocket API

Connect to `GET /ws` with a bearer token in the `token` query parameter or `Authorization` header:

```text
ws://localhost:8080/ws?token=<jwt>&topics=assets,marketplace
```

Supported subscription topics are `assets`, `transactions`, `marketplace`, and `all`. Clients send `{"action":"subscribe","topic":"assets"}` or `{"action":"unsubscribe","topic":"assets"}`.

Events use:

```json
{"type":"asset.updated","payload":{"assetId":1},"timestamp":"...","seq":42}
```

Supported types include `asset.created`, `asset.updated`, `asset.transferred`, `listing.created`, `listing.updated`, `listing.removed`, `transaction.new`, `ping`, and `auth.expiring`. Set `WEBSOCKET_ALLOWED_ORIGINS` or `FRONTEND_URL` to an explicit comma-separated origin allowlist. Production rejects missing or mismatched origins. Reconnect with exponential backoff and stop after the configured maximum attempt count.

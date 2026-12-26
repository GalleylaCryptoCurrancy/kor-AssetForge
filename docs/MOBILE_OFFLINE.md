# Mobile Offline Mode

The mobile app stays usable read-only when the device has no connection. It
shows the last data it saw and queues actions until connectivity returns.

## What works offline

| Feature | Offline behaviour |
|---|---|
| Marketplace (Browse) | Last loaded listings for each search and filter are shown, with a "Saved listings from ..." note |
| Portfolio | Last loaded portfolio and holdings are shown, with a "Saved portfolio from ..." note |
| Trade orders | The order is queued and submitted on reconnect, and the user is told it was queued |
| Everything else | Behaves as before (shows its normal error) |

A grey banner at the top of the app (`OfflineIndicator`) says when the device
is offline.

## How it works

| File | Role |
|---|---|
| `src/services/storage.ts` | AsyncStorage cache (`offline:cache:<key>`) and write queue (`offline:queue`) |
| `src/hooks/useAssets.ts` | `useMarketplaceAssets`, `usePortfolio` (react-query + cache fallback), `writeOrQueue` |
| `src/hooks/useOffline.ts` | NetInfo connectivity status, plus sync on reconnect |
| `src/components/OfflineIndicator.tsx` | Offline banner. Alerts if queued actions were rejected |

**Reads.** Every successful response is saved under its query key. If a request
fails without reaching the server (no HTTP response), the saved copy is
returned with `fromCache: true`. Server errors (4xx/5xx) are shown as errors
and are never masked by cached data.

**Writes.** `writeOrQueue` sends the request. If the server can't be reached,
the request is stored in the queue in order.

**Sync.** When NetInfo reports that the device went from offline to online,
the queue is replayed in order and all queries are refetched. Only one sync
runs at a time.

## Conflict resolution: server wins

Queued writes are replayed against current server state:

- `2xx`: applied and removed from the queue.
- `4xx` (validation error, `409` conflict, stale price, insufficient balance):
  dropped and reported. The banner component shows an alert with the number of
  rejected actions. The server state is kept and the local data is refetched.
- Network error or `5xx`: replay stops. That write and everything after it stay
  queued for the next reconnect, so order is preserved.

Cached reads are always replaced by fresh server data once online.

## Storage keys

| Key | Content |
|---|---|
| `offline:cache:assets:<params JSON>` | Marketplace search result |
| `offline:cache:portfolio` | Portfolio |
| `offline:queue` | Array of `{ id, method, url, data, createdAt }` |

`clearOfflineData()` removes all of these, for example on logout. The auth
token (`auth_token`) is not touched.

## Testing

Automated (`npm test`): cache round-trip and corruption, queue ordering,
flush success, server-wins drop, stop-and-keep on network/5xx, single flush
for concurrent callers, cache fallback in the data hooks, and sync on
reconnect.

Manual airplane-mode check (required on a device, can't be automated here):

1. Sign in online and open Browse and Portfolio so data is cached.
2. Turn on airplane mode. The offline banner should appear, and both screens
   should still show data with the "Saved ... from" note.
3. Place a trade. You should see "Queued".
4. Turn airplane mode off. The banner should disappear, the trade should be
   submitted, and the screens should refresh. If the server rejects the trade,
   an alert should appear.

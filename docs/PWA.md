# Progressive Web App (PWA)

kor-AssetForge ships PWA features so the app is installable and resilient on flaky networks.

## What is included
- **Web app manifest:** `frontend/src/app/manifest.ts` (served as `/manifest.webmanifest`) with name, icons, theme colors, and standalone display mode.
- **Icons:** `frontend/public/icons/` (192px, 512px, maskable 512px, Apple touch icon). Root-level copies remain in `frontend/public/` for broad compatibility.
- **Service worker:** `frontend/public/sw.js` (hand-written, works with Next.js/Turbopack builds).
- **Registration & update prompt:** `frontend/src/components/pwa/ServiceWorkerRegister.tsx` registers the SW in production and shows a reload toast when a new version is available.
- **Install prompt:** `frontend/src/components/pwa/InstallPrompt.tsx` handles the `beforeinstallprompt` flow (Chromium) and shows manual Add-to-Home-Screen instructions on iOS.
- **Offline indicator:** `frontend/src/components/pwa/OfflineIndicator.tsx`.
- **Offline fallback:** `frontend/src/app/offline/page.tsx` (client fallback UI) and `frontend/public/offline.html` (static fallback precached by the SW for navigation failures).
- **PWA utilities:** `frontend/src/lib/pwa.ts`.

## Caching strategy
The service worker (`public/sw.js`) uses conservative rules to avoid serving stale financial data:
- **Navigations (HTML):** network-first, then cached page, then `/offline.html`.
- **`/_next/static/*` (hashed build assets):** cache-first (immutable).
- **Same-origin static assets (icons/fonts/images):** stale-while-revalidate.
- **API / cross-origin / non-GET requests:** never cached (always network) so balances, orders, and wallet data stay live.

Bump `CACHE_VERSION` in `public/sw.js` when caching rules or the precache list change; old caches are purged on `activate`.

## Installability
- Desktop/Android Chromium: the in-app install prompt appears when the browser fires `beforeinstallprompt` (dismissal is remembered for 14 days).
- iOS Safari: users are shown Add to Home Screen instructions (iOS does not expose the install event).
- The app is installable when served over HTTPS (or localhost) with a valid manifest and service worker.

## Offline behavior
- Cached pages and static assets remain viewable offline.
- A fixed offline banner indicates connectivity loss.
- Trading, wallet, and live API actions require connectivity and resume when back online.

## Local testing
1. Build and run production mode (service worker registration is disabled in `next dev`):
   ```bash
   cd frontend
   npm run build && npm run start
   ```
2. Open Chrome DevTools > Application:
   - confirm Manifest is detected and icons load;
   - confirm `sw.js` is registered/activated;
   - use "Offline" to verify cached navigation and the offline fallback.
3. Run Lighthouse (PWA category) against the production build.

## Updating the service worker
When deploying a new version, the waiting worker triggers an in-app "Reload" toast (via `ServiceWorkerRegister`). Clicking Reload sends `SKIP_WAITING` to the new worker and refreshes the page.

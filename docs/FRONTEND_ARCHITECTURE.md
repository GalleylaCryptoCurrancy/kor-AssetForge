# Frontend Architecture — React Server Components

How the Next.js App Router frontend (`frontend/`) decides what runs on the
server and what runs in the browser, plus the audit behind issue #536
("All Components Client-Side Not Leveraging Next.js App Router RSC").

## The rule

In the App Router every component is a **Server Component by default**.
`"use client"` is an opt-in boundary, and it should be added only when a
component actually needs the browser:

| Needs `"use client"` | Server Component (no directive) |
| --- | --- |
| React state/effects/refs (`useState`, `useEffect`, `useRef`, …) | Pure rendering from props |
| Event handlers (`onClick`, `onChange`, `onError`, …) | Static/marketing content, tables, badges, stat cards |
| Browser APIs (`window`, `document`, `localStorage`, `navigator`) | Data fetching with `async`/`await` on the server |
| Context providers/consumers, custom hooks | Composition: rendering Client Components as children |
| Client-only libraries (Radix primitives, charts, wallet SDK UI) | Formatting/deriving values from serializable props |
| Next.js `error.tsx` / `global-error.tsx` (framework requirement) | `layout.tsx`, `loading.tsx`, metadata |

Two consequences worth remembering:

1. **The boundary is contagious downward.** Everything a Client Component
   imports joins the client bundle, even if it has no directive of its own.
   So removing `"use client"` from a presentational component only shrinks
   the bundle once its *parent* is a Server Component — but it is still the
   necessary first step, and it lets new server-rendered pages reuse the
   component without paying for it in JavaScript.
2. **Props crossing the boundary must be serializable.** A Server Component
   can render a Client Component and pass strings/numbers/plain objects,
   but not functions. Components whose API is a callback prop (for example
   `SearchBar`'s `onSearch`) therefore stay client-side.

## Audit (issue #536)

Measured with `grep -rlE "^[\"']use client[\"']" frontend/src` over the
162 `.ts`/`.tsx` files under `frontend/src`:

| Area | `"use client"` files (before) |
| --- | ---: |
| `app/**/page.tsx` | 19 of 19 pages |
| `app/**/error.tsx` + `global-error.tsx` (must be client) | 8 |
| `app/` other (providers, admin components) | 5 |
| `components/` (excluding `ui/`) | 76 |
| `components/ui/` (mostly Radix primitives) | 9 |
| `hooks/` + `lib/` | 3 |
| **Total** | **120 of 162 files** |

Classification method: every `"use client"` file was checked for hooks
(`use*`), event-handler props (`on*=`), browser globals
(`window`/`document`/`localStorage`/`navigator`), class-component lifecycle,
callback-prop APIs, and client-only imports. Files with none of those are
presentational and were converted; everything else was left alone.

### Converted to Server Components in this change

These nine components render only from props — no hooks, no handlers, no
browser APIs:

| Component | Why it is safe |
| --- | --- |
| `app/admin/components/MetricsDashboard.tsx` | Static metric cards |
| `components/AssetGrid.tsx` | Renders asset cards/links from props; the one interactive child (`UserContent`) keeps its own client boundary |
| `components/AssetPreview.tsx` | Derives totals from wizard data props (type-only import from `AssetWizard`) |
| `components/ComparisonTable.tsx` | Pure table + value formatting |
| `components/MetricsCard.tsx` | Stat card from props |
| `components/PoolStats.tsx` | Pool figures from props |
| `components/RewardsClaim.tsx` | Aggregates `pendingRewards` from props |
| `components/bundles/BundleAnalytics.tsx` | Aggregates bundle records from props |
| `components/verification/VerificationBadge.tsx` | Status badge from props |

Three of them also had value imports that were only used as types
(`AssetInfo`/`StellarWallet` from `lib/stellar`, `StakingPool` from
`StakingCard`, `BundleRecord` from `BundleList`). Those are now
`import type`, so a server render no longer evaluates the wallet/client
modules at runtime just to render a card.

Result: **120 → 111** `"use client"` files.

### Deliberately kept as Client Components

Examples from the audit, to stop future "clean-ups" breaking them:

- `app/**/error.tsx`, `app/global-error.tsx` — Next.js requires error
  boundaries to be Client Components.
- `components/ui/dialog.tsx`, `dropdown-menu.tsx`, `select.tsx`,
  `tabs.tsx`, `label.tsx`, `progress.tsx`, `separator.tsx`, `sonner.tsx` —
  Radix/`next-themes` primitives that need the browser.
- `components/MetadataViewer.tsx` — looks static, but its `next/image`
  `onError` handler swaps in a fallback image; handlers require client.
- `components/UserContent.tsx` — uses `useSyncExternalStore` because
  DOMPurify needs a DOM.
- `components/SearchBar.tsx`, `components/errors/SectionError.tsx` — their
  APIs are callback props (`onSearch`, the error `reset` function), so they
  belong on the client side of the boundary.
- `components/ErrorBoundary.tsx` — class component with lifecycle methods.
- All `app/**/page.tsx` for now — see the follow-up below. They hold wallet
  state, effects, and search params, so converting them is a page-split,
  not a directive removal.

## Patterns to follow

**1. Server page, client leaves.** Keep `page.tsx`/`layout.tsx` on the
server, fetch data there, and push interactivity into small Client
Components:

```tsx
// app/assets/page.tsx — Server Component (no directive)
import { AssetGrid } from "@/components/AssetGrid"; // server-rendered list
import { WalletConnect } from "@/components/WalletConnect"; // client leaf

export default async function AssetsPage() {
  const assets = await fetchAssets(); // runs on the server only
  return (
    <>
      <WalletConnect />
      <AssetGrid assets={assets} isLoading={false} />
    </>
  );
}
```

**2. Serializable props only.** Pass plain data across the boundary; pass
interactive behaviour by rendering the Client Component (or `children`)
instead of passing callbacks from the server.

**3. `import type` for type-only imports.** Importing a type as a value
from a client or wallet module drags that module into the server render.
`import type { StakingPool } from "@/components/StakingCard"` costs nothing
at runtime.

**4. Streaming with `loading.tsx` / Suspense.** Route segments already use
this (`app/loading.tsx`, `app/dashboard/loading.tsx`,
`app/analytics/loading.tsx`, `app/transactions/loading.tsx`, …): the shell
streams first, skeletons (`components/LoadingSkeleton.tsx`, itself a Server
Component) show while data loads. Add a `loading.tsx` beside any new
server-fetching page instead of a client-side spinner state.

**5. Secrets and heavy code stay server-side.** Data fetching in Server
Components can use server-only environment variables and SDKs without
shipping them to the browser. Never import `lib/stellar` wallet-signing
helpers into a component that only needs their types (see pattern 3).

## Follow-up (not in this change)

- **Split the 19 client `page.tsx` files** into a server `page.tsx`
  (metadata, data fetching, static layout) plus a `*Client.tsx` leaf
  holding wallet/state/effects — the pattern already used for asset
  detail. This is where the real bundle reduction lands, because it moves
  the boundary down the tree; it needs per-page testing with a connected
  wallet, so it should land page by page.
- **Measure before claiming.** No bundle-size reduction is claimed for
  this change: most converted components are still imported by client
  pages, so they remain in the client bundle until their parents are
  split. To measure a page split, run `npm run build` in `frontend/`
  before/after and compare the "First Load JS" column per route (or set
  `ANALYZE=true` with `@next/bundle-analyzer` if added).
- **Server data layer.** When pages move server-side, put shared fetching
  in `frontend/src/lib/` server-only modules (guarded with
  `import "server-only"`) rather than client `useEffect` fetches.

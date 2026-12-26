# Frontend Configuration

The Next.js frontend validates environment variables at build time in `frontend/src/env.ts` using Zod. If a required variable is missing or malformed, `next build` fails immediately with a descriptive error listing every invalid variable.

## Environment Variables

Copy `frontend/.env.example` to `frontend/.env.local` for local development:

```bash
cp frontend/.env.example frontend/.env.local
```

| Variable | Required | Default | Description |
| :--- | :--- | :--- | :--- |
| `NEXT_PUBLIC_API_URL` | **Yes** | — | Base URL of the Go backend API (e.g. `http://localhost:8080`). |
| `NEXT_PUBLIC_SITE_URL` | No | `http://localhost:3000` | Public origin used for metadata and Open Graph URLs. |
| `NEXT_PUBLIC_STELLAR_NETWORK` | No | `testnet` | Stellar network (`testnet`, `futurenet`, `mainnet`, or `public`). |
| `NEXT_PUBLIC_STELLAR_HORIZON_URL` | No | — | Horizon API URL for the selected Stellar network. |
| `NEXT_PUBLIC_WS_URL` | No | — | WebSocket server URL (defaults to `NEXT_PUBLIC_API_URL` if omitted). |
| `NEXT_PUBLIC_ADDITIONAL_IMAGE_DOMAINS` | No | — | Comma-separated hostnames allowed for `next/image`. |
| `NEXT_PUBLIC_SENTRY_DSN` | No | — | Sentry DSN for client error reporting. |
| `NEXT_PUBLIC_GITHUB_REPO` | No | — | Repository slug for issue links. |
| `NEXT_PUBLIC_SUPPORT_EMAIL` | No | — | Support contact email address. |
| `NEXT_PUBLIC_ANALYTICS_ID` | No | — | Analytics tracking ID. |
| `NEXT_PUBLIC_ENABLE_FEATURE_X` | No | — | Optional feature flag. |

## Usage in Code

Import the validated `env` object instead of reading `process.env` directly:

```ts
import { env } from "@/env";

const response = await fetch(`${env.NEXT_PUBLIC_API_URL}/api/v1/assets`);
```

## CI Validation

CI verifies both:

1. `npm run check:env` — ensures every variable in `frontend/src/env.ts` is documented in `frontend/.env.example`.
2. `npm run build` — executes `next.config.ts`, which imports `frontend/src/env.ts` and fails the build if required variables are missing or invalid.

# Frontend Performance and Code Splitting

Next.js App Router pages are route-level boundaries and should remain route-oriented. Heavy marketplace and chart code must not be imported from shared layout or page entry points.

## Bundle strategy

- Keep route pages small and load route-specific components with `next/dynamic`.
- Load marketplace bundle management components only when the bundles route is visited.
- Load wallet providers and Stellar SDK integrations only for wallet or transaction flows.
- Keep chart libraries behind route or feature boundaries.
- Measure route chunks with the Next.js bundle analyzer and track results in CI rather than relying on an application-wide bundle limit.

The bundles route uses dynamic imports for its form, list, and analytics components. Loading fallbacks are rendered while feature chunks are requested.

## Image strategy

- Use `next/image` or the `OptimizedImage` wrapper for raster UI and asset images.
- Set `sizes` for responsive layouts and do not request source-resolution assets for small placements.
- Provide blur placeholders for visual stability.
- Configure additional remote hosts through `NEXT_PUBLIC_ADDITIONAL_IMAGE_DOMAINS`.
- Process uploaded JPEG and PNG files into 320px, 640px, and 1280px variants when source dimensions permit.

## Measurement

Record baseline and candidate bundle data for the same routes and network profile. Track initial JavaScript, route chunk size, First Contentful Paint, and image transfer bytes. Regressions should be investigated against the route baseline; reported reductions must be measured rather than estimated.

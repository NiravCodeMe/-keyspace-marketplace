# Release-candidate changes

- Preserved the original Windows-generated npm lockfile, removed bundled OS-specific dependencies and stale `dist` from deliverable.
- Catalog: adjacent-transposition search, min/max price range, in-stock filtering, price-sort unavailable items last; componentized catalog pages.
- Cart: new `/api/cart/quote`, handles duplicate quantities, canonical server display snapshots, one persisted cart/request ID record, unchanged refresh keeps ID, in-flight guard, lost-response retry test.
- Checkout: existing-order check within immediate transaction, validated request ID, stock concurrency test and mismatch protection.
- Auth/API: bounded rate limit, dummy password hash for unknown account, strict JSON media type, explicit-length SQL strings, CSP/HSTS/other headers.
- UI: login return path survives refresh, stock limit messaging, loading indicator, keyboard skip link, focus styles, favicon, mobile cart and sticky desktop summary.
- Verification: six Go tests with race detector, TypeScript strict typecheck, fifteen controller/live-API checks; enhanced real browser test and CI.
- Updated run, publish and interview documentation. Public deployment and browser/Vite production verification still pending due sandbox restrictions.

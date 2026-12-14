# Testing

## Automated checks

| Suite | Coverage |
|---|---|
| `TestSearch` | Partial, typo, adjacent-transposition, case-insensitive, unrelated queries |
| `TestPBKDF2` | Known PBKDF2-HMAC-SHA256 vector |
| `TestMarketplace` | Home/store, auth and cookies, cross-origin rejection, price and inventory rollback, duplicate checkout, mismatched reuse, keys, ownership, logout, out-of-stock display |
| `TestQuoteAndAvailability` | Duplicate offer stock count, unknown IDs, quote non-reservation, in-stock and price filters, sold-out ordering |
| `TestConcurrentCheckout` | Two concurrent requests for the last unit: one success, one conflict, one order, stock zero |
| `TestAuthThrottleAndHeaders` | Limit/reset, actual 429 and Retry-After, JSON media type, origin and security headers |
| `tests/frontend_integration.cjs` | 15 controller/API checks, React static markup, real Go HTTP calls, persisted cart/ID, checkout return path, response loss/retry, logout |
| `tests/browser_smoke.py` | Real browser desktop flow, typo/filters, cart quote, auth return after reload, payment, receipt reload, logout, mobile overflow |

Go and frontend-controller checks passed locally (see final verification). The integration harness uses a synchronous state adapter and a simulated cookie jar; it does not exercise DOM events, real browser cookie behavior, or CSS. Playwright is intentionally separate; it could not complete in the sandbox because browser navigation was blocked by policy.

## Commands

`cd backend && go test -race -v ./... && go vet ./...`

`cd frontend && npm ci && npm run typecheck && npm run build`

With a fresh server running at localhost:8080, `npm run test:integration --prefix frontend`. Set `MARKETPLACE_URL` if using a different port. The test creates a fictional account and purchases a demo key; use a test DB. Install Python Playwright (`pip install playwright`, `python -m playwright install chromium`), then run `python tests/browser_smoke.py` from repository root. CI performs the build and both integration/browser checks against a fresh Docker service.

## Manual acceptance

1. Home shows DB-driven hero, trending, deals and benefits. Inspect `/api/home` in DevTools.
2. Search `neom`, `noen`, `front`, `frntier`; Neon Frontier appears. Search `zzzzzz` shows empty state.
3. Filter Steam/Europe and min/max price; sort ascending, toggle in-stock; clear filters.
4. Product shows region, stock and three seeded seller offers; choose a different seller.
5. Cart survives reload; remove lines, refresh prices, compare total. Try checkout unsigned.
6. Register using fictional email, refresh login page, confirm return to checkout; complete demo payment.
7. Inspect demo key, reload order, open history, log out. Verify order page is protected; a second user cannot see another user's key.
8. Verify at 390px mobile and 1440px desktop, keyboard focus, no horizontal overflow, no console errors, readable contrasts.
9. Repeat critical flow on live HTTPS URL after deployment. Confirm GitHub Actions passes and reviewers can access repo.

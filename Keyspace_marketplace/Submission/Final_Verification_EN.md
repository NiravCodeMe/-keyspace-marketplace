# Final local verification — 14 December 2026

## Evidence for this release candidate

| Check | Result |
|---|---|
| Go 1.23.2 `go test -count=1 -race -v ./...` | PASS — six test functions |
| `go vet ./...` | PASS |
| Go native compilation | PASS |
| Live HTTP `/api/health` | PASS |
| Full strict TypeScript `tsc --noEmit` using uploaded dependency tree | PASS |
| React controller/live Go HTTP integration | PASS — 15 checks |
| Revised Vite production build | BLOCKED: Linux native Rollup/esbuild dependencies missing in Windows-origin node_modules; npm DNS unavailable |
| Real browser end-to-end | BLOCKED by local browser policy (`ERR_BLOCKED_BY_ADMINISTRATOR`) |
| Docker build | NOT RUN: Docker unavailable in assistant sandbox |
| GitHub Actions / Render deployment | NOT RUN: no connected deployment accounts |
| Full AI transcript | Candidate must share actual ChatGPT and VS Code histories |

The candidate's uploaded baseline contained a Windows-generated `dist` and npm lockfile. Those artifacts predated this revision; the lockfile is retained, but `dist` and OS-specific `node_modules` are not included. Generate a fresh production build with `npm ci && npm run build` in the frontend folder. Do not present the old bundle as the revised release.

## What the tests establish

The Go tests include search transposition, PBKDF2 vector, protected orders, cookie flags, origin rejection, rollback, idempotent retry, conflicting request reuse, inventory concurrency, quote duplicate handling, availability/price filters and rate limiting. The frontend integration test executes the actual React controller methods and renders static markup while talking to a running Go HTTP server. It verifies home/store/details, cart storage and refresh, login return path, registration, lost checkout response, safe retry, order history and logout. It uses a synchronous state adapter and simulated cookie jar: no DOM, real browser cookie enforcement, visual layout or standard Vite build are implied.

## Remaining mandatory submission gates

1. Clean npm install and production build; Docker and real browser smoke test on Windows/CI.
2. GitHub repository accessible to reviewers, successful CI, live public HTTPS deployment and public smoke test.
3. Actual full AI history from every agent, English CV and email with verified links.

Render's free web-service filesystem is ephemeral; orders and users can reset after restarts or spin-down. The app is a fictional demo, not production-grade infrastructure. The source and documentation are ready for release verification, not a claim that the assignment has already been published or submitted.

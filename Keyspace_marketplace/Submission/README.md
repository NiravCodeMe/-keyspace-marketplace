# Keyspace — digital game marketplace

**Eneba Software Engineer Intern Assignment 2027 · Release candidate**

Keyspace is an independent, fictional marketplace inspired by Eneba's purple-and-yellow interface. It implements the entire requested purchase journey: discover games, compare seller offers, add an offer to a cart, authenticate, complete a simulated checkout and receive a demo key. No real products, payment cards, money, or redeemable game keys are involved. It is not affiliated with Eneba.

## Quick start

**Docker Desktop / Docker Engine (recommended, Windows, macOS, Linux):** open a terminal in this repository and run:

```sh
docker build -t keyspace .
docker run --rm -p 127.0.0.1:8080:8080 -e DB_PATH=/data/keyspace.db -v keyspace-data:/data keyspace
```

Open <http://localhost:8080>. The first startup seeds 12 games, three fictional sellers and 36 offers. If the named volume is not writable on your Docker installation, run `docker run --rm -p 127.0.0.1:8080:8080 keyspace` for an ephemeral demo instead. Windows launcher: `powershell -ExecutionPolicy Bypass -File .\scripts\start.ps1`.

**Try the demo:** search `noen` (a transposed-letter typo), select Neon Frontier, compare the three seller offers, buy one, refresh the cart quote, register using a fictional email such as `reviewer@example.test` and a unique password, and pay in demo mode. Inspect the `DEMO-` key and order history. Do not reuse a real password.

## Development setup

Requirements: Node.js 22, npm, Go 1.23+, a C compiler and system SQLite headers/library. On Debian/Ubuntu/WSL install `build-essential libsqlite3-dev`. Docker avoids native toolchain setup on Windows.

```sh
# terminal 1, from repository root
cd backend
go run .

# terminal 2, from repository root
cd frontend
npm ci
npm run dev
```

Open the Vite URL (usually <http://localhost:5173>). The Vite proxy forwards API calls to Go on port 8080. For a production build, `cd frontend && npm ci && npm run build`. The Go server serves `../frontend/dist` by default when launched from `backend/`.

| Environment variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | HTTP port |
| `DB_PATH` | `market.db` | SQLite file |
| `STATIC_DIR` | `../frontend/dist` | Compiled frontend |
| `SECURE_COOKIE` | `false` | Set to `true` behind HTTPS only |

## Assignment coverage

| Requirement | Implementation |
|---|---|
| React / TypeScript | React 18, strict TypeScript, Vite, reusable catalog pages and shared API utilities |
| PHP or Go / REST or GraphQL | Go HTTP REST API |
| Database | SQLite with relationships, constraints, indexes and idempotent seed scripts |
| Backend-driven homepage | Ordered hero, trending games, deals, benefits; each is populated from database queries |
| Store | Platform, region, minimum/maximum price, availability, relevance/popularity/price/name sorting |
| Search | Global search, substring and token prefix matching, fuzzy matching including adjacent transpositions |
| Product details | Product information, region, price comparison, stock and fictional seller ratings |
| Cart & checkout | Local persisted cart, server quote, login required, transactional server price/stock validation, idempotent retry, demo key delivery |
| Authentication & orders | Salted password hashing, expiring HttpOnly session cookie, logout, rate limiting, ownership checks |
| Visual design | Purple/yellow responsive interface, original SVG art, loading/empty/error states, keyboard focus and reduced motion |
| Deliverables | Source and deployment config included; public repo, deployed URL and full AI histories must be supplied by candidate |

## Structure

```text
backend/              Go HTTP routing, catalog/search, cart quote, checkout, DB, tests
frontend/src/         App controller, catalog pages, shared components, API and typed models
frontend/public/art/  Original SVG cover art
frontend/package-lock.json  Reproducible npm dependency resolution
scripts/              Launch and verification helpers
tests/               Controller/live-API integration and Playwright browser checks
.github/workflows/    GitHub Actions validation
docs/                Architecture, workflow, tests, AI decision record
Dockerfile            Multi-stage frontend/backend container
render.yaml           Free-tier Render deployment blueprint
```

See [architecture and interview guide](docs/ARCHITECTURE.md), [testing](docs/TESTING.md), [release verification](docs/FINAL_VERIFICATION.md), [release workflow](docs/WORKFLOW.md), and [AI usage](docs/AI_USAGE.md).

## Verification

```sh
cd backend && go vet ./... && go test -race -v ./...
# in a separate terminal, from repository root
cd frontend && npm ci && npm run typecheck && npm run build
# while a fresh app runs on localhost:8080, from frontend/
npm run test:integration
```

The integration test drives the actual frontend controller and renders React markup against a real Go HTTP server, including a simulated lost payment response. It is not a browser test. The browser test is `python tests/browser_smoke.py` after `pip install playwright` and `python -m playwright install chromium` (run from repository root, with the app running). Both are wired into GitHub Actions. Windows Docker verification: `powershell -ExecutionPolicy Bypass -File .\scripts\verify.ps1` (add `-Browser` after installing Playwright); Linux/WSL/macOS: `bash scripts/verify.sh` (set `BROWSER_TEST=1` to include Playwright).

**Local release evidence:** six Go test functions passed with the race detector, `go vet` and Go compilation passed, full TypeScript typecheck passed, and 15 frontend-controller/live-API checks passed. The uploaded baseline contained a Windows-built Vite `dist`; the modified version still requires a standard Vite production build in an environment that can install the correct native npm packages. Browser navigation is blocked in the assistant sandbox, and Docker is unavailable there. CI and public deployment are not yet verified. See the [verification report](docs/FINAL_VERIFICATION.md) for precise status.

## Deploy (free tier)

1. Publish **this source folder only** as a GitHub repository accessible to reviewers. Commit the lockfile, `.github/`, `.gitignore`, `Dockerfile` and `render.yaml`. Never commit `node_modules`, `dist`, local databases, secrets, or the private CV/chat attachments.
2. In [Render](https://dashboard.render.com/) create a free Docker Web Service from that repository (root directory: repository root). Alternatively create a Blueprint from `render.yaml`. For manual configuration set `SECURE_COOKIE=true`, `DB_PATH=/tmp/keyspace.db`, and health check `/api/health`. Render supplies the HTTPS URL. Follow the build logs.
3. Run/inspect GitHub Actions. Open the public HTTPS URL in a private browser window, wait through any cold start, and test the complete demo flow. Use the actual public URL and repo link in the email.
4. Free Render services have ephemeral local storage and may spin down after inactivity; database changes, including demo orders, can disappear on restart. The seed data returns at startup. This is a deliberate demo trade-off, not durable production hosting. See [Render free-tier limitations](https://render.com/docs/free).

## Scope and limitations

Single-instance modular monolith with one SQLite connection and request serialization. Full catalog scan is intentionally simple for 12 products. Password hashing uses PBKDF2-HMAC-SHA256 with a random salt; for production use a maintained password-hashing package and database driver, distributed rate limiting, durable storage and monitoring. No email verification, password reset, real payment provider, pre-issued real keys, seller administration or production security audit. Local cart is a convenience snapshot, not authoritative pricing; multiple independent tabs are not synchronized. The AI record is a decision summary, not the required full chat transcript. The candidate must share all actual prompts and responses from ChatGPT and VS Code agents and be able to explain the implementation.

# Architecture and interview guide

## System design

```mermaid
flowchart LR
  B[Browser: React + TypeScript] -->|same-origin JSON| G[Go HTTP API]
  G --> H[Homepage blocks]
  G --> S[Catalog and fuzzy search]
  G --> Q[Cart quote]
  G --> A[Auth and sessions]
  G --> C[Transactional checkout and orders]
  H & S & Q & A & C --> D[(SQLite)]
```

- React owns display and navigation. `App.tsx` controls state and route changes; `catalog-pages.tsx` renders homepage, store and product views; `components.tsx` provides shared UI; `market.ts` owns fetch, cart persistence and money formatting; `types.ts` defines API data contracts.
- Go is one of the permitted languages. `main.go` owns HTTP routing, authentication, cookies and security middleware. `catalog.go` implements filters and ranking; `cart.go` provides non-reserving cart quotes; `checkout.go` handles purchases and order retrieval; `db.go` wraps the system SQLite library with CGo. This deliberately avoids a third-party Go driver for the offline development environment; a maintained `database/sql` driver would be preferable for production.
- A single SQLite connection and request mutex serialize access. A single-container deployment serves both static assets and API under one origin, avoiding cross-origin cookie/CORS complexity. Prices are integer cents.

## Data model

```mermaid
erDiagram
 PRODUCTS ||--o{ OFFERS : has
 SELLERS ||--o{ OFFERS : supplies
 USERS ||--o{ SESSIONS : owns
 USERS ||--o{ ORDERS : places
 ORDERS ||--|{ ORDER_ITEMS : contains
 OFFERS ||--o{ ORDER_ITEMS : purchased_as
```

`homepage_blocks` defines order, copy and block type. `homepage_benefits` supplies individual benefit labels and icons. Each block queries its data at request time. Products and offers are separate because multiple sellers can list the same game at different prices and stock. Orders store snapshots of title/seller/price and a unique generated demo key. A unique `(user_id, request_id)` protects against repeated purchases. Session tokens are random and stored as hashes.

## REST contract

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/health` | Health check |
| GET | `/api/home` | Ordered DB-driven hero, trending, deals, benefits |
| GET | `/api/products?q=noen&platform=Steam&region=GLOBAL&min=1000&max=3000&available=true&sort=price-asc` | Search/filter/sort; prices in cents |
| GET | `/api/products/:id` | Product and in-stock seller offers |
| POST | `/api/cart/quote` | `{offerIds: [11,12]}` → `{items,total_cents}`; one line per ID, `available` flag |
| GET | `/api/me` | Current session user or null |
| POST | `/api/register`, `/api/login` | `{email,password}`; issue session cookie |
| POST | `/api/logout` | Revoke session |
| POST | `/api/checkout` | `{requestId,offerIds,expectedTotal}`; authenticated |
| GET | `/api/orders` | Current user's orders |
| GET | `/api/orders/:id` | Current user's order and keys |

Errors use `{error: "message"}` and HTTP status codes. Keys never appear in public product APIs.

## Search and catalog

`norm` lowercases Unicode letters and digits, maps punctuation to spaces. `relevance` assigns exact match 100, contiguous substring 80, token prefixes 25, and lower scores for fuzzy matches. Every query term must match. Optimal string alignment distance (a restricted Damerau–Levenshtein variant) counts insertion, deletion, substitution and adjacent transposition; `noen` matches `Neon`. Terms with 3–5 characters allow one edit, longer terms two. Short terms require prefix or substring match. The API filters by platform, region, minimum/maximum price and available stock; explicitly selected sort overrides relevance. Sold-out products sort last by price. The catalog scan and edit-distance matrix are sufficient for 12 games, but not a large marketplace (consider full-text/search index and pagination).

## Cart, payment and idempotency

```mermaid
sequenceDiagram
  participant UI as React
  participant API as Go
  participant DB as SQLite
  UI->>API: quote offer IDs (optional refresh)
  API->>DB: read prices and stock
  API-->>UI: current cart snapshot
  UI->>API: checkout with ID and expected total
  API->>DB: BEGIN IMMEDIATE
  API->>DB: find existing user/request ID
  alt same request already committed
    DB-->>API: original order and keys
    API-->>UI: original receipt
  else new request
    API->>DB: validate offers, decrement inventory
    alt changed total or insufficient stock
      API->>DB: ROLLBACK
      API-->>UI: 409 Conflict
    else valid
      API->>DB: insert order, items and demo keys; COMMIT
      API-->>UI: receipt and keys
    end
  end
```

The client stores cart and request ID atomically in one localStorage record. A genuine mutation rotates the ID; refreshing unchanged prices does not. A quote counts repeated offers against stock and never reserves inventory. Checkout revalidates the database in an immediate transaction; expected total is a confirmation guard, not the payable amount. A duplicate request returns the original order only if ordered offer IDs and total match. Mismatched reuse returns 409. The React controller keeps its cart and ID if a response is lost, permitting a safe retry. An in-flight guard blocks overlapping checkout/cart actions in the same instance. Separate tabs are not synchronized; idempotency is scoped to the authenticated user and request ID.

## Authentication and security

PBKDF2-HMAC-SHA256 with 600,000 iterations and a random 16-byte salt; constant-time comparison. Login for an unknown account performs a dummy hash to avoid a simple timing discrepancy. Session tokens contain 32 random bytes; only SHA-256 token hashes are persisted. Cookies are HttpOnly, SameSite=Strict, expire after seven days, and Secure is enabled behind HTTPS. Login replaces the previous session when provided; logout invalidates it. Queries for orders include user ID. Cross-origin mutation requests are rejected using Origin and Fetch Metadata. JSON media type and input sizes are validated. Parameterized SQLite bindings preserve embedded NUL length. CSP, frame denial, nosniff, permissions policy and HTTPS HSTS protect the demo. A bounded in-memory per-peer limiter permits 20 auth attempts per minute; reverse proxies may share a peer address. Do not treat this as comprehensive production protection.

## Trade-offs and interview practice

1. Explain why product/offer and order/order-item tables differ.
2. Trace a query `noen` from the URL to the ranking algorithm and React product cards.
3. Explain why a quote does not reserve stock and why checkout revalidates the current price.
4. Show how a failed multi-item checkout rolls back earlier inventory decrements.
5. Explain why a lost response must retry with the same ID; show the integration test simulating this.
6. Explain opaque sessions, cookie flags, password hashing and order ownership.
7. Discuss limitations: serialized DB, full scan, ephemeral hosting storage, CGo wrapper, in-memory rate limiting, no real payments, no durable real keys. A production system would use a maintained driver, durable DB, robust auth and payment/webhook state, monitoring and security review.
8. Review the code yourself and explain which parts AI generated. Do not claim manual authorship or tests you did not run.

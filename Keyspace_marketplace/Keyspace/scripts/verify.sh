#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$PWD"
WORK=$(mktemp -d)
PID=''
cleanup(){ if [[ -n "$PID" ]]; then kill "$PID" 2>/dev/null || true; fi; rm -rf "$WORK"; }
trap cleanup EXIT
(cd backend && go vet ./... && go test -race -v ./... && go build -o "$WORK/keyspace" .)
(cd frontend && npm ci && npm run build)
PORT=${VERIFY_PORT:-18765} DB_PATH="$WORK/market.db" STATIC_DIR="$ROOT/frontend/dist" "$WORK/keyspace" > "$WORK/server.log" 2>&1 &
PID=$!
for _ in $(seq 1 30); do if curl -fsS "http://127.0.0.1:${VERIFY_PORT:-18765}/api/health" >/dev/null; then break; fi; sleep 1; done
export MARKETPLACE_URL="http://127.0.0.1:${VERIFY_PORT:-18765}"
curl -fsS "$MARKETPLACE_URL/api/health"
(cd frontend && npm run test:integration)
if [[ "${BROWSER_TEST:-0}" == 1 ]]; then python tests/browser_smoke.py; fi

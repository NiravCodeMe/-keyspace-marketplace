#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
docker info >/dev/null
docker build -t keyspace .
docker volume create keyspace-data >/dev/null
printf 'Open http://localhost:8080 after startup. Ctrl+C stops the server.\n'
docker run --rm -p 127.0.0.1:8080:8080 -e DB_PATH=/data/keyspace.db -v keyspace-data:/data keyspace

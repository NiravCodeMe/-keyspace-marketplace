FROM node:22-bookworm-slim AS frontend
WORKDIR /build
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM golang:1.23-bookworm AS backend
WORKDIR /build
RUN apt-get update && apt-get install -y --no-install-recommends libsqlite3-dev && rm -rf /var/lib/apt/lists/*
COPY backend/ ./
RUN CGO_ENABLED=1 go test ./... && CGO_ENABLED=1 go build -trimpath -o /keyspace .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates libsqlite3-0 && rm -rf /var/lib/apt/lists/* && useradd --system --create-home appuser
WORKDIR /app
RUN mkdir -p /data && chown appuser:appuser /data
COPY --from=backend /keyspace ./keyspace
COPY --from=frontend /build/dist ./public
ENV STATIC_DIR=/app/public DB_PATH=/tmp/keyspace.db PORT=8080
USER appuser
EXPOSE 8080
CMD ["/app/keyspace"]

# Quickstart — Document Management MVP

This quickstart is intentionally minimal and storage-agnostic. It assumes:

- **Frontend**: React + TypeScript + Vite + Tailwind
- **Backend**: Go (Gin + GORM)
- **Dependencies**:
  - Postgres (metadata + audit + outbox)
  - MinIO (S3-compatible blob storage) *or* local disk blob storage
  - OpenSearch (metadata/search index)

## Prereqs

- Go (version TBD by repo; plan assumes Go 1.22+)
- Node.js (for the frontend; version TBD)
- Docker (for Postgres/MinIO/OpenSearch in local dev and integration testing)

## Run locally (dev)

### 1) Configure backend environment

Minimum (local disk blob storage):

- `DMS_HTTP_ADDR=:8080`
- `DMS_DB_DSN=postgres://...`
- `DMS_BLOB_BACKEND=disk`
- `DMS_BLOB_DISK_ROOT=./var/blobs`
- `DMS_OPENSEARCH_ENDPOINT=http://localhost:9200`
- `DMS_OPENSEARCH_INDEX=dms-documents-v1`
- `DMS_AUTH_JWKS_URL=...` (or a dev auth mode if supported by the implementation)

If using MinIO blob storage:

- `DMS_BLOB_BACKEND=minio`
- `DMS_MINIO_ENDPOINT=http://localhost:9000`
- `DMS_MINIO_BUCKET=dms`
- `DMS_MINIO_ACCESS_KEY=minioadmin`
- `DMS_MINIO_SECRET_KEY=minioadmin`
- `DMS_MINIO_USE_SSL=false`

### 2) Start dependencies

Use docker-compose (recommended) to start:

- Postgres
- OpenSearch
- MinIO (if using `DMS_BLOB_BACKEND=minio`)

### 3) Start the API server

- `go run ./backend/cmd/dms-api`

### 4) Start the frontend

- `cd frontend`
- `npm install`
- `VITE_API_BASE_URL=http://localhost:8080/api/v1 npm run dev`

### 5) Validate health

- `GET http://localhost:8080/api/v1/health`

## Run tests

- Go unit tests (library-first): `go test ./...`
- Go integration tests: `go test ./... -tags=integration` (expected to use docker-compose deps)
- Contract tests: under `backend/tests/contract` (envelope, error codes, expected headers)

## Troubleshooting

- `BACKEND_UNAVAILABLE`: check dependency health via `/api/v1/health`.
- `NOT_FOUND` for forbidden entities: may be intentional to prevent enumeration (policy).
- Indexing delays: OpenSearch is eventually consistent; confirm outbox worker is running.

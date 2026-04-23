# Implementation Plan: Document Management Platform (MVP)

**Branch**: `[001-document-management-mvp]` | **Date**: 2026-04-23 | **Spec**: `specs/001-document-management-mvp/spec.md`
**Input**: Feature specification from `specs/001-document-management-mvp/spec.md`

## Summary

Deliver a Document Management MVP as **two deployables**:

1. **Frontend**: React + TypeScript + Vite + Tailwind (SPA)
2. **Backend**: Go API using Gin + GORM, with Postgres for metadata/audit, OpenSearch for search/indexing, and a storage-agnostic blob layer backed by **MinIO (S3-compatible)** and/or **local disk**.

The backend remains **library-first**: domain services (folders/documents/authz/audit/events/search) are built as reusable packages that are wired into Gin handlers.

## Technical Context

> Any item marked **NEEDS CLARIFICATION** would be a gate failure, but the provided architecture overview resolves the major unknowns.

- **Frontend**: React + TypeScript + Vite + TailwindCSS
- **Backend**: Go (assume 1.22+; if the repo pins a different version, follow the repo standard)
- **HTTP framework**: Gin
- **ORM**: GORM
- **Metadata DB**: Postgres
- **Search**: OpenSearch (index for document metadata/searchable fields)
- **Blob storage**: storage abstraction with adapters:
  - Local disk (dev/test)
  - MinIO (S3-compatible)
- **Migrations**: Use a Go migration tool (default recommendation: `golang-migrate/migrate`; if the repo already standardizes on another, use the repo standard)
- **Testing**:
  - Go: `go test` unit/contract/integration
  - Frontend: unit/component tests (Vitest) + minimal e2e smoke (optional)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Library-first**: PASS — domain packages are independent; Gin handlers are adapters.
- **Simplicity-first**: PASS — minimal moving parts; search/indexing is behind an interface and can run “best-effort” in MVP.
- **Test-first**: PASS — explicit contract + authz + audit tests precede handler implementation.
- **API-first**: PASS — endpoints/schemas defined in `spec.md` + `contracts/openapi.md`.
- **Storage-agnostic**: PASS — blob + metadata interfaces; adapters for Postgres/MinIO/disk.
- **Security-first + audit**: PASS — centralized authz + audit pipeline for sensitive actions.
- **Search-first**: PASS — OpenSearch + outbox/eventing ensures index updates are planned with failure modes.
- **Extensibility**: PASS — plugin/event hooks defined; core functional without plugins.

## Assumptions

- **Auth provider** is external; backend validates bearer tokens (JWT) but does not implement a full IdP.
- **Tenant resolution** comes from token claims and is required for all requests.
- **Preview** in MVP is primarily “safe inline rendering” for a small allowlist (e.g., PDF, images) OR a signed download URL in an iframe; anything else falls back to download.
- **Search scope** for MVP is metadata-only (title/tags/properties, maybe filename). Full-text content extraction is explicitly out of scope.

## Risks & Mitigations

- **Search consistency** (Postgres is source-of-truth, OpenSearch eventually consistent)
  - Mitigation: outbox + retry worker; APIs return metadata from Postgres, not from OpenSearch.
- **Large uploads** through Gin + reverse proxy timeouts
  - Mitigation: streaming uploads, size limits, and clear 413 mapping; document “available” only after blob write + DB commit.
- **Multi-tenant access control leaks via search**
  - Mitigation: index includes `tenant_id` and authorization filters; never query OpenSearch without tenant filter.
- **GORM schema drift** if auto-migrate is used
  - Mitigation: disable auto-migrate in production; use explicit SQL migrations.

## Deliverables (MVP)

- Backend API with endpoints matching `contracts/openapi.md`
- Postgres schema + migrations for folders/documents/versions/properties/audit/outbox
- Blob adapters: local disk + MinIO
- OpenSearch indexing pipeline (metadata indexing) + search endpoints readiness
- Frontend SPA implementing P1/P2 flows
- Tests: unit + contract + integration (including deps via docker-compose)

## Project Structure

### Documentation (this feature)

```text
specs/001-document-management-mvp/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── openapi.md
└── tasks.md
```

### Source Code (recommended)

```text
backend/
├── cmd/
│   └── dms-api/
├── internal/
│   ├── api/
│   │   ├── middleware/
│   │   ├── responders/
│   │   └── v1/
│   ├── app/
│   ├── config/
│   ├── domain/
│   │   ├── folders/
│   │   ├── documents/
│   │   ├── authz/
│   │   ├── audit/
│   │   ├── events/
│   │   ├── search/
│   │   └── plugins/
│   ├── storage/
│   │   ├── postgres/
│   │   ├── blob/
│   │   └── outbox/
│   └── observability/
├── migrations/
└── tests/
    ├── contract/
    ├── integration/
    └── unit/

frontend/
├── src/
│   ├── app/
│   ├── routes/
│   ├── components/
│   ├── api/
│   └── auth/
└── tests/
```

## Architecture Overview

### Runtime components

- **Frontend SPA** served separately (static hosting or behind a web server).
- **Backend API** exposes REST under `/api/v1`.
- **Postgres** stores metadata, audit, and outbox.
- **Blob storage** stores document bytes (local disk or MinIO).
- **OpenSearch** stores search index for metadata/searchable fields.

### Request/command flow (write)

1. Gin middleware sets correlation ID, authenticates principal, resolves tenant.
2. Handler calls domain service (e.g., `documents.Service`).
3. Domain service:
   - Performs centralized authz
   - Persists metadata (Postgres via repositories)
   - Writes blob (MinIO/disk via `BlobStore`)
   - Creates audit event
   - Enqueues outbox event for indexing/plugins
4. Background worker publishes outbox events to:
   - OpenSearch indexer
   - Plugin subscribers

### Read flow

- Primary reads (folders/docs/doc versions) come from Postgres.
- Search reads (when implemented) query OpenSearch with mandatory tenant filter and return document IDs, then hydrate from Postgres to apply business rules and prevent stale data issues.

## API Surface Alignment

Endpoints are defined in `spec.md` and summarized in `contracts/openapi.md`. The backend plan implements them as Gin route groups under `/api/v1`:

- `auth` routes
- `folders` routes
- `documents` routes
- `audit` routes
- `health` route

## Storage Layer Design

### Postgres

- Schema aligns with `data-model.md`.
- Use explicit migrations (do not rely on GORM auto-migrate).
- Multi-tenant scoping is mandatory in every query (`tenant_id`).

### BlobStore interface

- `Put(ctx, key, r, opts) (BlobInfo, error)`
- `Get(ctx, key) (io.ReadCloser, BlobInfo, error)`
- `Delete(ctx, key) error` (optional for MVP if soft-delete only)
- `Health(ctx) error`

Adapters:
- **Disk**: atomic write (temp + rename), fsync, checksum.
- **MinIO**: S3 SDK, multipart for large files, same key layout.

Key layout (stable internal contract):
- `tenants/{tenantId}/documents/{documentId}/versions/{versionId}`

## Search Layer Design (OpenSearch)

### Index shape (MVP)

- Index name: `dms-documents-v1` (versioned)
- Fields:
  - `tenant_id` (keyword)
  - `document_id` (keyword)
  - `folder_id` (keyword)
  - `title` (text + keyword)
  - `filename` (text + keyword)
  - `tags` (keyword[])
  - `properties` (object of keyword/text; shallow MVP)
  - timestamps (`created_at`, `updated_at`)
  - `deleted_at` (date, nullable)

### Indexing pipeline

- Domain services emit `document.created`, `document.metadata_updated`, `document.deleted`, `folder.moved`, etc.
- Events are persisted in `domain_events` outbox table.
- Worker consumes outbox and updates OpenSearch.
- Failure modes:
  - If OpenSearch is down: outbox retains events; retries with backoff.
  - If an event is poison: mark as failed with reason and alert; do not block core API.

## Configuration

### Frontend

- `VITE_API_BASE_URL` (e.g., `http://localhost:8080/api/v1`)
- Optional: auth provider config (issuer/audience) depending on chosen IdP.

### Backend (env vars suggested)

- `DMS_HTTP_ADDR` (e.g., `:8080`)
- `DMS_DB_DSN` (Postgres DSN)
- `DMS_BLOB_BACKEND` (`disk` | `minio`)
- `DMS_BLOB_DISK_ROOT`
- `DMS_MINIO_ENDPOINT`, `DMS_MINIO_BUCKET`, `DMS_MINIO_ACCESS_KEY`, `DMS_MINIO_SECRET_KEY`, `DMS_MINIO_USE_SSL`
- `DMS_OPENSEARCH_ENDPOINT`, `DMS_OPENSEARCH_USERNAME`, `DMS_OPENSEARCH_PASSWORD`, `DMS_OPENSEARCH_INDEX`
- `DMS_AUTH_JWT_ISSUER`, `DMS_AUTH_JWT_AUDIENCE`, `DMS_AUTH_JWKS_URL` (or a custom verifier config)
- `DMS_LOG_LEVEL`

## Test Strategy (test-first)

### Unit tests

- Folder cycle prevention
- Document version incrementing and invariants
- Authorization decisions (default deny; anti-enumeration policy)
- BlobStore disk adapter atomic write + checksum
- MinIO adapter (mocked client) request formation
- Outbox enqueue semantics

### Contract tests (API-first)

- Envelope shape for JSON success/errors
- Stable error codes and HTTP mappings (see `spec.md`)
- Pagination meta shape
- Correlation ID propagation
- Streaming endpoints: correct headers, no envelope

### Integration tests

- Using docker-compose dependencies (Postgres + MinIO + OpenSearch):
  - Upload → list → download checksum equality
  - Forbidden access returns policy-correct 403/404 without leakage
  - Audit events created for upload/download/metadata updates and denied access
  - Outbox event created and consumed; OpenSearch document indexed
  - Health endpoint reflects dependency health

## Phase 2 Planning — Concrete Work Breakdown

> Stop criteria for planning: produce actionable steps, keep MVP scope, and preserve extension points.

### Phase 2.1 — Repo scaffolding & dev environment

1. Add `backend/` and `frontend/` directory skeletons (if not already present).
2. Add docker-compose for local dev: Postgres + OpenSearch + MinIO.
3. Define a minimal configuration loader in backend (`internal/config`) with validation.
4. Add a `GET /api/v1/health` endpoint that checks DB + blob + OpenSearch health.

### Phase 2.2 — Backend domain contracts (tests first)

1. Define interface contracts:
   - `MetadataStore` repositories (folders/documents/versions/properties)
   - `BlobStore`
   - `AuditStore`
   - `Authorizer`
   - `OutboxStore` + `EventBus`
   - `SearchIndexer` (OpenSearch adapter behind interface)
2. Write unit tests for invariants + error mapping contracts.

### Phase 2.3 — Postgres schema + repository implementation

1. Implement SQL migrations aligning to `data-model.md`.
2. Implement GORM models mapped to schema (or explicit repository queries) without auto-migrate.
3. Build repository layer with tenant scoping enforced.
4. Integration tests against Postgres.

### Phase 2.4 — Blob adapters

1. Disk adapter:
   - Stable key layout
   - Atomic writes + checksum
2. MinIO adapter:
   - Put/Get streaming
   - Multipart for large uploads
3. Integration tests using MinIO.

### Phase 2.5 — AuthN/AuthZ + audit

1. Implement JWT token verifier middleware.
2. Implement centralized authorization policy + tests.
3. Implement audit publisher and Postgres storage (append-only).
4. Ensure all sensitive operations emit audit events:
   - upload, download, preview, metadata update, folder mutations, denied access.

### Phase 2.6 — REST API handlers (Gin)

1. Implement route groups to match `contracts/openapi.md`.
2. Implement JSON envelope responders + error mapping.
3. Implement streaming endpoints:
   - download
   - preview
4. Add idempotency key support for uploads/mutations (P1 best-effort).

### Phase 2.7 — Search indexing and (optional) search endpoint

1. Implement outbox worker that consumes events and calls `SearchIndexer`.
2. Implement OpenSearch index mapping creation/migration (versioned index name).
3. Implement minimal `GET /api/v1/search` (optional for MVP unless spec adds it) OR keep internal indexer only while ensuring events are emitted.

### Phase 2.8 — Frontend SPA

1. Initialize Vite React TS + Tailwind.
2. Implement auth screens and token storage.
3. Folder browser: tree + breadcrumb + doc table with pagination.
4. Document detail: metadata editor, versions list, preview/download.
5. Upload UI: progress, abort/retry, error rendering.

### Phase 2.9 — Quality gates / CI

1. Add contract/integration test execution to CI.
2. Add linters/formatters (Go fmt/vet; frontend eslint/prettier) if repo standard supports them.
3. Add security checklist automation where feasible (secrets scan, dependency audit).

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| (none) |  |  |

# Tasks: Document Management Platform (MVP)

**Feature**: `001-document-management-mvp`

**Input**: Design documents in `specs/001-document-management-mvp/` (`plan.md`, `spec.md`, `data-model.md`, `contracts/openapi.md`, `research.md`, `quickstart.md`)

**Notes**:
- This list is organized by **user story** (US1..US4) and split into **Cross-cutting**, **Backend**, and **Frontend** so work can be parallelized without losing dependency ordering.
- Tasks marked **[P]** can usually be done in parallel (different files, no hard dependency).
- Tests are **not mandated** by the spec, but this plan includes a small set of **contract + integration** tasks where they unlock independent validation and prevent regressions.

---

## Dependencies & execution order

- Phase 1 (Setup) → Phase 2 (Foundational) → US1 (P1) → US2 (P1) → US3 (P2) → US4 (P2) → Polish

---

## Parallel execution examples (per story)

- **US1**: Backend folder browse endpoints + frontend folder tree/list UI can proceed in parallel once Phase 2 is done.
- **US2**: Backend multipart upload + blob adapters + frontend upload UI can proceed in parallel.
- **US3**: Backend preview streaming + frontend viewer/preview UI can proceed in parallel.
- **US4**: Backend metadata/folder mutation endpoints + frontend metadata editor + search UI can proceed in parallel.

---

# Phase 1 — Setup

## Cross-cutting

- [ ] T001 Create top-level project folders per plan in `backend/` and `frontend/`
- [ ] T002 [P] Add root-level `README.md` with local dev overview and links to `specs/001-document-management-mvp/quickstart.md`

## Backend

- [ ] T003 Initialize Go module for API service in `backend/go.mod`
- [ ] T004 Create API entrypoint and basic buildable server skeleton in `backend/cmd/dms-api/main.go`
- [ ] T005 [P] Add backend dev tooling (format/lint/test targets) in `backend/Makefile`

## Frontend

- [ ] T006 Initialize Vite React + TypeScript app in `frontend/` (Vite config + package scripts)
- [ ] T007 [P] Add frontend formatting/linting baseline (ESLint + Prettier) in `frontend/eslint.config.*` and `frontend/.prettierrc*`
- [ ] T008 Add TailwindCSS + PostCSS config and wire into Vite in `frontend/tailwind.config.*`, `frontend/postcss.config.*`, `frontend/src/index.css`
- [ ] T009 Create frontend env config wiring for API base URL in `frontend/.env.example` and `frontend/src/config/env.ts`

---

# Phase 2 — Foundational (blocking prerequisites)

## Cross-cutting

- [ ] T010 Add docker-compose stack for local dependencies (Postgres + OpenSearch + MinIO) in `backend/docker-compose.yml`
- [ ] T011 Add shared `.env.example` values for backend + frontend in `backend/.env.example` and `frontend/.env.example`

## Backend — API conventions, config, and observability

- [ ] T012 Implement backend config loader (env vars from plan) in `backend/internal/config/config.go`
- [ ] T013 Implement structured logging + request correlation middleware in `backend/internal/observability/logging.go` and `backend/internal/api/middleware/correlation_id.go`
- [ ] T014 Implement standard JSON responder envelope + error envelope helpers in `backend/internal/api/responders/envelope.go` and `backend/internal/api/responders/errors.go`
- [ ] T015 Implement error code mapping table (AUTH_REQUIRED, FORBIDDEN, NOT_FOUND, VALIDATION_ERROR, CONFLICT, PAYLOAD_TOO_LARGE, UNSUPPORTED_MEDIA_TYPE, BACKEND_UNAVAILABLE, INTERNAL_ERROR) in `backend/internal/api/responders/error_codes.go`
- [ ] T016 Implement request validation helpers (bind + field errors → VALIDATION_ERROR) in `backend/internal/api/responders/validation.go`

## Backend — AuthN/AuthZ (incl. dev session convenience)

- [ ] T017 Define principal + tenant context plumbing in `backend/internal/domain/authz/principal.go`
- [ ] T018 Implement Bearer auth middleware with pluggable verifier (JWT verifier + dev verifier) in `backend/internal/api/middleware/authn.go` and `backend/internal/security/authn/verifier.go`
- [ ] T019 Implement centralized authorizer interface + default-deny RBAC policy skeleton in `backend/internal/domain/authz/authorizer.go` and `backend/internal/domain/authz/policy.go`
- [ ] T020 Implement dev/demo auth session endpoints (`POST/DELETE /api/v1/auth/session`) behind config flag in `backend/internal/api/v1/auth/handlers.go`

## Backend — Persistence (Postgres + GORM) + migrations

- [ ] T021 Add Postgres connection + GORM initialization with tenant-safe defaults in `backend/internal/storage/postgres/db.go`
- [ ] T022 Add migrations framework and initial migration files in `backend/migrations/0001_init.sql` (folders/documents/document_versions/document_properties/audit_events/domain_events)
- [ ] T023 Implement GORM models matching `data-model.md` (Folder/Document/DocumentVersion/DocumentProperty/AuditEvent/DomainEvent) in `backend/internal/storage/postgres/models/*.go`

## Backend — Persistence tests (fast unit/integration)

- [ ] T023a [P] Add repository tests for tenant-scoped queries (folders/documents/properties) using a test Postgres DB in `backend/internal/storage/postgres/repo/*_test.go`

## Backend — Core abstractions (repos, blob, outbox, search)

- [ ] T024 Define repository interfaces for folders/documents/versions/properties/audit/outbox in `backend/internal/domain/repo/interfaces.go`
- [ ] T025 Implement Postgres repository implementations (tenant-scoped queries) in `backend/internal/storage/postgres/repo/*.go`
- [ ] T026 Define BlobStore interface + BlobInfo (checksum/size/content-type/etag-ish) in `backend/internal/storage/blob/blobstore.go`
- [ ] T027 [P] Implement Disk BlobStore adapter with atomic write + checksum in `backend/internal/storage/blob/disk/store.go`
- [ ] T028 [P] Implement MinIO BlobStore adapter (S3-compatible) in `backend/internal/storage/blob/minio/store.go`
- [ ] T029 Implement outbox enqueue + worker skeleton (poll, lock, retry) in `backend/internal/storage/outbox/worker.go`
- [ ] T030 Define OpenSearch client wrapper + indexer interface (metadata-only) in `backend/internal/search/opensearch/client.go` and `backend/internal/search/opensearch/indexer.go`

## Backend — Search integration tests

- [ ] T030a Add integration test: upload/update metadata → outbox worker indexes → search endpoint returns hydrated docs in `backend/tests/integration/search_indexing_test.go`

## Backend — Contract/integration tests (minimal but high value)

- [ ] T031 [P] Add contract tests for JSON envelopes + error codes + correlation header in `backend/tests/contract/envelope_test.go`
- [ ] T032 [P] Add contract tests for streaming endpoints behavior (no envelope on success; envelope only before streaming begins) in `backend/tests/contract/streaming_test.go`
- [ ] T033 [P] Add contract tests for `GET /folders/{id}/children` pagination documents-only semantics in `backend/tests/contract/folder_children_pagination_test.go`
- [ ] T034 [P] Add contract tests for ETag + If-Match conflict rules on `PATCH /documents/{id}` in `backend/tests/contract/etag_if_match_test.go`
- [ ] T035 Add integration test harness with docker-compose deps (db/minio/opensearch) in `backend/tests/integration/harness_test.go`

## Frontend — app shell + API client foundation

- [ ] T036 Create frontend app shell layout + routing (react-router) in `frontend/src/app/App.tsx` and `frontend/src/routes/routes.tsx`
- [ ] T037 Implement frontend API client wrapper (base URL, auth header injection, error mapping to user-safe messages) in `frontend/src/api/client.ts`
- [ ] T038 Implement auth state holder + dev sign-in UI (using `/auth/session` in dev) in `frontend/src/auth/auth.ts` and `frontend/src/routes/SignInPage.tsx`
- [ ] T039 Build shared UI primitives (button/input/modal/toast/loading skeleton) in `frontend/src/components/ui/*`

---

# Phase 3 — User Story 1: Sign in and browse documents (Priority: P1) 🎯 MVP

**Goal**: User signs in and browses folder hierarchy and sees a paginated list of documents with key metadata.

**Independent test**: With a seeded tenant root + sample folders/docs, user can navigate folders and see children; unauthorized folder access doesn’t disclose existence.

## Backend (US1)

- [ ] T040 [US1] Implement folder domain service (root, get by id, children listing) with authz checks in `backend/internal/domain/folders/service.go`
- [ ] T041 [US1] Implement document read/list service (by folder) with tenant scoping + authz in `backend/internal/domain/documents/service_read.go`
- [ ] T042 [US1] Implement `GET /api/v1/folders/root` handler in `backend/internal/api/v1/folders/handlers.go`
- [ ] T043 [US1] Implement `GET /api/v1/folders/{folderId}` handler in `backend/internal/api/v1/folders/handlers.go`
- [ ] T044 [US1] Implement `GET /api/v1/folders/{folderId}/children` handler with documents-only pagination + independent sorting for folders/documents in `backend/internal/api/v1/folders/handlers.go`
- [ ] T045 [US1] Implement `GET /api/v1/documents/{documentId}` handler in `backend/internal/api/v1/documents/handlers_read.go`
- [ ] T046 [US1] Add anti-enumeration behavior (policy-controlled 404 vs 403 for forbidden reads) in `backend/internal/api/responders/errors.go`

## Frontend (US1)

- [ ] T047 [US1] Implement authenticated app route guard + redirect to sign-in in `frontend/src/auth/RequireAuth.tsx`
- [ ] T048 [US1] Implement folder tree + breadcrumb navigation components in `frontend/src/components/folders/FolderTree.tsx` and `frontend/src/components/folders/Breadcrumbs.tsx`
- [ ] T049 [US1] Implement folder page fetching `GET /folders/{id}/children` and rendering folders + paginated documents table in `frontend/src/routes/FolderPage.tsx`
- [ ] T050 [US1] Implement document row UI (title/filename/size/content-type/uploaded/updated) in `frontend/src/components/documents/DocumentTable.tsx`
- [ ] T051 [US1] Implement document detail page skeleton fetching `GET /documents/{id}` in `frontend/src/routes/DocumentDetailPage.tsx`

---

# Phase 4 — User Story 2: Upload and download documents (Priority: P1)

**Goal**: User uploads file into a folder and can later download the exact bytes.

**Independent test**: Upload a file (50MB OK), see it listed, download it, compare checksum/size.

## Backend (US2)

- [ ] T052 [US2] Implement document create/upload service (create Document + Version(1), blob Put, checksum, audit, outbox event) in `backend/internal/domain/documents/service_upload.go`
- [ ] T053 [US2] Implement multipart parsing + validation (title required, file required, size limits) in `backend/internal/api/v1/documents/handlers_upload.go`
- [ ] T054 [US2] Implement `POST /api/v1/documents` endpoint and return Document with etag in `backend/internal/api/v1/documents/handlers_upload.go`
- [ ] T055 [US2] Implement `POST /api/v1/documents/{documentId}/versions` (new revision) in `backend/internal/api/v1/documents/handlers_versions.go`
- [ ] T056 [US2] Implement streaming download endpoint `GET /api/v1/documents/{documentId}/versions/{versionId}/download` with correct headers (and ensure JSON error only before streaming begins) in `backend/internal/api/v1/documents/handlers_stream.go`
- [ ] T057 [US2] Implement audit emission for upload/download and access denied in `backend/internal/domain/audit/service.go`
- [ ] T058 [US2] Ensure outbox events are written for document.created + document.version_uploaded in `backend/internal/domain/events/types.go` and `backend/internal/storage/outbox/repo.go`

## Frontend (US2)

- [ ] T059 [US2] Implement upload UI (select files, title, tags/properties minimal, per-file progress) in `frontend/src/components/documents/UploadPanel.tsx`
- [ ] T060 [US2] Wire upload API call to `POST /documents` (multipart) with progress callbacks in `frontend/src/api/documents.ts`
- [ ] T061 [US2] Implement download button in document detail page calling `GET .../download` and saving file in `frontend/src/components/documents/DownloadButton.tsx`
- [ ] T062 [US2] Refresh folder list after upload success (invalidate queries/state) in `frontend/src/routes/FolderPage.tsx`

---

# Phase 5 — User Story 3: View documents in the browser (Priority: P2)

**Goal**: User previews a supported document safely in-browser (PDF/images), others fall back to download.

**Independent test**: Upload a PDF/image; open document detail; preview renders; unsupported type shows download-only.

## Backend (US3)

- [ ] T063 [US3] Define preview allowlist + content-type rules in `backend/internal/domain/documents/preview.go`
- [ ] T064 [US3] Implement `GET /api/v1/documents/{documentId}/versions/{versionId}/preview` streaming endpoint (authz + allowlist) in `backend/internal/api/v1/documents/handlers_stream.go`
- [ ] T065 [US3] Add `UNSUPPORTED_MEDIA_TYPE` behavior for preview when not allowed in `backend/internal/api/responders/errors.go`

## Frontend (US3)

- [ ] T066 [US3] Implement document preview panel (iframe/pdf + image renderer) with fallback messaging in `frontend/src/components/documents/PreviewPanel.tsx`
- [ ] T067 [US3] Add "Preview" tab/action to document detail page and wire to `/preview` endpoint in `frontend/src/routes/DocumentDetailPage.tsx`

---

# Phase 6 — User Story 4: Manage metadata and folders + search UI (Priority: P2)

**Goal**: User can manage folders, edit metadata with optimistic concurrency, and perform metadata search (MVP readiness includes indexing pipeline + search endpoint).

**Independent test**: Create/rename/move folder, edit doc metadata with If-Match conflict handling, run a metadata search query that returns expected docs.

## Backend (US4)

- [ ] T068 [US4] Implement folder mutation service (create/rename/move/delete-empty) incl. cycle prevention in `backend/internal/domain/folders/service_mutation.go`
- [ ] T069 [US4] Implement folder mutation endpoints (`POST /folders`, `PATCH /folders/{id}`, `POST /folders/{id}:move`, `DELETE /folders/{id}`) in `backend/internal/api/v1/folders/handlers_mutation.go`
- [ ] T070 [US4] Implement document metadata update service that updates `etag` on change and enforces If-Match when provided in `backend/internal/domain/documents/service_metadata.go`
- [ ] T071 [US4] Implement `PATCH /api/v1/documents/{documentId}` endpoint (If-Match → 409 CONFLICT on mismatch; LWW if absent) in `backend/internal/api/v1/documents/handlers_metadata.go`
- [ ] T072 [US4] Implement `GET /api/v1/documents/{documentId}/versions` endpoint (paginated) in `backend/internal/api/v1/documents/handlers_versions.go`
- [ ] T073 [US4] Implement outbox worker → OpenSearch indexer for metadata events (best-effort, retries, tenant filter) in `backend/internal/storage/outbox/worker.go` and `backend/internal/search/opensearch/indexer.go`
- [ ] T074 [US4] Implement metadata search endpoint querying OpenSearch then hydrating from Postgres (`GET /api/v1/search/documents?q=...&folderId?&tags?&page&pageSize`) in `backend/internal/api/v1/search/handlers.go`

  - Note: Endpoint path MUST align with `contracts/openapi.md` once added there; if keeping it internal for MVP, document it in `spec.md` and `openapi.md`.

## Frontend (US4)

- [ ] T075 [US4] Implement folder create/rename/move UI actions and wire to backend endpoints in `frontend/src/components/folders/FolderActions.tsx`
- [ ] T076 [US4] Implement document metadata editor (title/tags/properties) with If-Match header handling and conflict UX in `frontend/src/components/documents/MetadataEditor.tsx`
- [ ] T077 [US4] Wire document metadata update calls (`PATCH /documents/{id}` with If-Match) in `frontend/src/api/documents.ts`
- [ ] T078 [US4] Implement search UI (query input + filters + results list) and wire to `GET /search/documents` in `frontend/src/routes/SearchPage.tsx` and `frontend/src/api/search.ts`

---

# Final Phase — Polish & cross-cutting concerns

## Cross-cutting

- [ ] T079 [P] Update `specs/001-document-management-mvp/quickstart.md` with exact run steps and environment variables once implementation lands
- [ ] T080 [P] Add security hardening checklist notes (no secrets in logs, safe error messages) in `backend/internal/observability/logging.go`
- [ ] T081 Add end-to-end smoke script (happy path: sign-in → browse → upload → download → preview → metadata update → search) in `specs/001-document-management-mvp/checklists/requirements.md`

## Backend

- [ ] T082 Add `/api/v1/health` endpoint including db/blob/opensearch dependency status in `backend/internal/api/v1/health/handlers.go`
- [ ] T083 Add backend graceful shutdown + timeouts (streaming-safe) in `backend/internal/app/server.go`

## Frontend

- [ ] T084 Add global error boundary + friendly error pages (401/403/404/503) in `frontend/src/app/ErrorBoundary.tsx`
- [ ] T085 [P] Add basic accessibility pass on core pages (keyboard nav + focus states) in `frontend/src/index.css` and relevant components

# Tasks — Document Management Platform (MVP)

**Feature**: `001-document-management-mvp`  
**Source**: `specs/001-document-management-mvp/spec.md`, `specs/001-document-management-mvp/plan.md`, `specs/001-document-management-mvp/contracts/openapi.md`  
**Generated**: 2026-04-23

This task list is **dependency-ordered**, **test-first**, **library-first**, **API-first**, and explicitly covers **storage adapters**, **search/event readiness**, **security (authn/authz)**, **audit logging**, and minimal **UI e2e/smoke flows**.

---

## Dependency graph (user story completion order)

- **Phase 1 (Setup)** → **Phase 2 (Foundational)** → **US1 (P1)** → **US2 (P1)** → **US3 (P2)** → **US4 (P2)** → **Polish**

Rationale:
- US1 establishes auth session + folder/doc browse primitives.
- US2 depends on blob + versioning and contract-tested streaming download.
- US3 builds on download authorization + content-type handling.
- US4 builds on folder/document mutation primitives with ETag/conflict rules.

---

## Parallel execution examples (by story)

- **Foundational**: BlobStore adapters, MetadataStore adapters, API contract test harness, and authn middleware can be built in parallel once the module skeleton exists.
- **US1**: Backend browse endpoints and frontend folder browser page can proceed in parallel once the contract tests + auth/session endpoint exist.
- **US2**: Blob upload pipeline and UI upload widget can proceed in parallel once multipart contract and storage adapter tests exist.
- **US3**: Preview backend streaming and UI preview component can proceed in parallel.
- **US4**: Folder operations and document metadata editor can proceed in parallel.

---

## Implementation strategy (MVP-first)

- Deliver **US1 end-to-end** first (auth session + browse folders/docs + minimal UI).
- Add **US2** next (upload + download + audit proof + checksum verification).
- Add **US3** (preview for a small safe set of content types).
- Add **US4** (folder CRUD/move + metadata edits + conflict handling).
- Keep plugins/outbox/event bus minimal but present so later search/indexing can subscribe.

---

# Phase 1 — Setup (project initialization)

- [ ] T001 Initialize Go backend module/workspace under `backend/` (go.mod, base folders per plan) in `backend/`
- [ ] T002 Add baseline backend build/testing tooling (Makefile or scripts) in `backend/Makefile` (or `backend/scripts/`) to run unit/contract/integration test suites
- [ ] T003 Add baseline configuration loader and env var docs in `backend/internal/app/config/config.go` and `specs/001-document-management-mvp/quickstart.md`
- [ ] T004 Add minimal HTTP server skeleton + router mountpoint in `backend/cmd/dms-api/main.go`
- [ ] T005 Add docker-compose for dev dependencies (Postgres, MinIO optional) in `backend/docker-compose.yml`
- [ ] T006 Add CI entrypoint for `go test ./...` (and integration tag) in `.github/workflows/backend.yml`

# Phase 2 — Foundational (blocking prerequisites)

## Contract test harness (API-first)

- [ ] T007 Write contract tests for JSON envelope + error envelope shape in `backend/tests/contract/envelope_test.go`
- [ ] T008 Write contract tests for correlation ID behavior (echo + header always present) in `backend/tests/contract/correlation_id_test.go`
- [ ] T009 Write contract tests for pagination `meta` shape on list endpoints in `backend/tests/contract/pagination_test.go`
- [ ] T010 Write contract tests for auth-required behavior (401 + `AUTH_REQUIRED`) across all protected endpoints in `backend/tests/contract/auth_required_test.go`
- [ ] T011 Write contract tests for streaming endpoints (no envelope, headers, correlation id) in `backend/tests/contract/streaming_contract_test.go`

## Core domain contracts (library-first)

- [ ] T012 Define domain error types + HTTP mapping table tests in `backend/internal/api/responders/errors_test.go` and `backend/internal/domain/errors/errors.go`
- [ ] T013 Define `Principal` + context helpers + tests in `backend/internal/domain/authz/principal_test.go` and `backend/internal/domain/authz/principal.go`
- [ ] T014 Define `Authorizer` interface + default-deny policy stub + unit tests in `backend/internal/domain/authz/authorizer_test.go` and `backend/internal/domain/authz/authorizer.go`
- [ ] T015 Define audit event definitions + redaction tests in `backend/internal/domain/audit/audit_test.go` and `backend/internal/domain/audit/audit.go`
- [ ] T016 Define domain event types + in-process bus + tests in `backend/internal/domain/events/bus_test.go` and `backend/internal/domain/events/bus.go`

## Security middleware + policy enforcement (security-first)

- [ ] T017 Write authn middleware tests (Bearer parsing, principal injection, 401 on missing/invalid) in `backend/internal/api/middleware/authn_middleware_test.go`
- [ ] T018 Implement token verifier interface + dev verifier + tests in `backend/internal/security/authn/verifier_test.go` and `backend/internal/security/authn/verifier.go`
- [ ] T019 Implement authn middleware in `backend/internal/api/middleware/authn_middleware.go`
- [ ] T020 Write authorization enforcement tests (service-layer default deny; anti-enumeration 404 vs 403 policy) in `backend/internal/domain/authz/policy_test.go`
- [ ] T021 Implement centralized RBAC policy rules in `backend/internal/domain/authz/policy.go`

## Storage interfaces + adapter tests (storage-first)

- [ ] T022 Define `MetadataStore`/repositories interfaces + transaction contract tests in `backend/internal/storage/metadata/interfaces_test.go` and `backend/internal/storage/metadata/interfaces.go`
- [ ] T023 Define `AuditStore` interface + append-only contract tests in `backend/internal/storage/auditstore/interfaces_test.go` and `backend/internal/storage/auditstore/interfaces.go`
- [ ] T024 Define `BlobStore` interface + error contract tests (not found, unavailable, checksum mismatch) in `backend/internal/storage/blob/interface_test.go` and `backend/internal/storage/blob/interface.go`
- [ ] T025 [P] Write LocalFS blob adapter tests (atomic write, checksum/size, tenant-scoped paths) in `backend/internal/storage/blob/localfs/localfs_test.go`
- [ ] T026 [P] Implement LocalFS blob adapter in `backend/internal/storage/blob/localfs/localfs.go`
- [ ] T027 [P] Write S3-compatible blob adapter tests (request formation, multipart threshold) in `backend/internal/storage/blob/s3/s3_test.go`
- [ ] T028 [P] Implement S3-compatible blob adapter in `backend/internal/storage/blob/s3/s3.go`

## Database schema + adapters (library-first)

- [ ] T029 Write migration tests (apply/rollback sanity) in `backend/tests/integration/migrations_test.go`
- [ ] T030 Implement initial SQL migrations for tenants/folders/documents/versions/properties/audit/outbox in `backend/migrations/0001_init.up.sql` and `backend/migrations/0001_init.down.sql`
- [ ] T031 Add `sqlc` configuration + generated query package skeleton in `backend/sqlc.yaml` and `backend/internal/storage/metadata/postgres/sqlc/`
- [ ] T032 Write Postgres metadata adapter tests (CRUD + tenant scoping) using test DB in `backend/internal/storage/metadata/postgres/metadata_store_test.go`
- [ ] T033 Implement Postgres metadata store adapter in `backend/internal/storage/metadata/postgres/metadata_store.go`
- [ ] T034 Write Postgres audit store adapter tests (append-only + query filters) in `backend/internal/storage/auditstore/postgres/audit_store_test.go`
- [ ] T035 Implement Postgres audit store adapter in `backend/internal/storage/auditstore/postgres/audit_store.go`

## API app wiring + health (API-first)

- [ ] T036 Write health endpoint contract tests (db/blob health mapping to `BACKEND_UNAVAILABLE`) in `backend/tests/contract/health_contract_test.go`
- [ ] T037 Implement `/api/v1/health` handler and wiring in `backend/internal/api/v1/health.go` and `backend/internal/api/router.go`
- [ ] T038 Implement HTTP middleware chain (correlation, recovery, structured access logs) in `backend/internal/api/middleware/` and `backend/internal/api/router.go`

---

# Phase 3 — User Story 1 (P1): Sign in and browse documents

**Goal**: User can sign in, browse folder tree, and view paginated document lists without leaking unauthorized info.

**Independent test criteria**:
- Using a seeded tenant/folder/doc set, a user with access can: get root, list children, fetch document details.
- A user without access gets policy-correct 401/404/403 with no data leakage.
- UI can sign in and render folder tree + document list.

## Backend (tests first)

- [ ] T039 [US1] Write auth session endpoint contract tests in `backend/tests/contract/auth_session_contract_test.go`
- [ ] T040 [US1] Implement `POST /api/v1/auth/session` + `DELETE /api/v1/auth/session` handlers in `backend/internal/api/v1/auth.go`
- [ ] T041 [US1] Write folder read/list contract tests (`/folders/root`, `/folders/{id}`, `/children`) in `backend/tests/contract/folders_contract_test.go`
- [ ] T042 [US1] Write storage adapter tests for folder listing + pagination in `backend/internal/storage/metadata/postgres/folders_repo_test.go`
- [ ] T043 [US1] Implement folder repositories (sqlc queries + repo methods) in `backend/internal/storage/metadata/postgres/folders_repo.go` and `backend/internal/storage/metadata/postgres/sqlc/queries.sql`
- [ ] T044 [US1] Write `folders.Service` authorization + invariants unit tests in `backend/internal/domain/folders/service_test.go`
- [ ] T045 [US1] Implement `folders.Service` (get root/get/list children) in `backend/internal/domain/folders/service.go`
- [ ] T046 [US1] Write document list/read contract tests (`GET /documents/{id}`, embedded latest version summary) in `backend/tests/contract/documents_read_contract_test.go`
- [ ] T047 [US1] Write storage adapter tests for document list/read and tenant scoping in `backend/internal/storage/metadata/postgres/documents_repo_test.go`
- [ ] T048 [US1] Implement document read/list repositories in `backend/internal/storage/metadata/postgres/documents_repo.go` and `backend/internal/storage/metadata/postgres/sqlc/queries.sql`
- [ ] T049 [US1] Write `documents.Service` read-path unit tests (authz, not-found/forbidden behavior) in `backend/internal/domain/documents/service_read_test.go`
- [ ] T050 [US1] Implement `documents.Service` read paths in `backend/internal/domain/documents/service_read.go`
- [ ] T051 [US1] Implement folder/document HTTP handlers for read/browse endpoints in `backend/internal/api/v1/folders.go` and `backend/internal/api/v1/documents.go`

## Security + audit (tests first)

- [ ] T052 [US1] Write audit tests for denied access decision events (`access.denied`) in `backend/internal/domain/audit/publisher_test.go`
- [ ] T053 [US1] Implement audit publisher (writes to AuditStore with correlation/principal context) in `backend/internal/domain/audit/publisher.go`
- [ ] T054 [US1] Add middleware/unit tests to ensure every request produces correlation ID and safe access log fields (no secrets) in `backend/internal/api/middleware/logging_middleware_test.go`

## Frontend (minimal, smoke + e2e)

- [ ] T055 [P] US1: Create frontend app skeleton + routing (SignIn, Browser, DocumentDetail) in `frontend/app/` (framework per repo conventions)
- [ ] T056 [P] US1: Implement typed API client (envelope + error mapping + correlation header) in `frontend/app/api/client.ts`
- [ ] T057 [US1] Implement sign-in/sign-out UI flow in `frontend/app/routes/signin.tsx` and `frontend/app/auth/session.ts`
- [ ] T058 [US1] Implement folder browser page (tree + breadcrumbs + doc table) in `frontend/app/routes/browser.tsx`
- [ ] T059 [US1] Add minimal frontend smoke/e2e test: sign in → browse root → open folder in `frontend/tests/e2e/us1_browse.spec.ts`

---

# Phase 4 — User Story 2 (P1): Upload and download documents

**Goal**: User uploads a document into a folder, sees it listed, and can download it with identical bytes; actions are audit-logged.

**Independent test criteria**:
- Upload returns Document with version 1.
- Download returns same checksum/size as uploaded.
- Audit contains `document.uploaded` and `document.downloaded` (and failure events when denied).

## Backend (tests first)

- [ ] T060 [US2] Write contract tests for `POST /documents` multipart upload (validation, media type, idempotency key) in `backend/tests/contract/documents_upload_contract_test.go`
- [ ] T061 [US2] Write storage adapter tests for create document + version transaction semantics in `backend/internal/storage/metadata/postgres/tx_create_document_test.go`
- [ ] T062 [US2] Implement SQL + repo transaction to create document + version(1) + properties in `backend/internal/storage/metadata/postgres/tx_create_document.go`
- [ ] T063 [US2] Write `documents.Service` upload unit tests (authz, validation, blob put, checksum) in `backend/internal/domain/documents/service_upload_test.go`
- [ ] T064 [US2] Implement `documents.Service` upload (blob first or staged, then metadata tx; failure cleanup) in `backend/internal/domain/documents/service_upload.go`
- [ ] T065 [US2] Write contract tests for `GET .../download` streaming (headers, authz, audit) in `backend/tests/contract/documents_download_contract_test.go`
- [ ] T066 [US2] Write `documents.Service` download unit tests (authz, blob get, range optional) in `backend/internal/domain/documents/service_download_test.go`
- [ ] T067 [US2] Implement `documents.Service` download in `backend/internal/domain/documents/service_download.go`
- [ ] T068 [US2] Implement HTTP handlers for upload + download in `backend/internal/api/v1/documents_upload_download.go`

## Audit + authorization (tests first)

- [ ] T069 [US2] Write audit pipeline tests for upload/download success and failure outcomes in `backend/internal/domain/audit/audit_events_test.go`
- [ ] T070 [US2] Implement audit event emission for upload/download (including pre-stream audit record) in `backend/internal/domain/documents/audit_hooks.go`
- [ ] T071 [US2] Write authz tests for upload/download permissions and anti-enumeration behavior in `backend/internal/domain/authz/documents_policy_test.go`

## Storage adapter integration tests

- [ ] T072 [US2] Write integration test: upload → list → download checksum equality (Postgres + LocalFS) in `backend/tests/integration/us2_upload_download_localfs_test.go`
- [ ] T073 [P] US2: Write integration test: upload → download via S3 adapter (MinIO) in `backend/tests/integration/us2_upload_download_s3_test.go`

## Frontend (minimal)

- [ ] T074 [US2] Implement upload UI component with progress + error mapping in `frontend/app/components/UploadPanel.tsx`
- [ ] T075 [US2] Implement download action (link/button) in `frontend/app/components/DocumentTable.tsx`
- [ ] T076 [US2] Add minimal e2e smoke: upload file → appears in list → download and verify size (fixture) in `frontend/tests/e2e/us2_upload_download.spec.ts`

---

# Phase 5 — User Story 3 (P2): View documents in the browser

**Goal**: User can preview supported file types safely; unsupported types fall back to download.

**Independent test criteria**:
- Backend preview endpoint enforces same authz as download.
- For supported types, response is streamable and UI renders.
- For unsupported types, API returns `UNSUPPORTED_MEDIA_TYPE` and UI shows download-only.

## Backend (tests first)

- [ ] T077 [US3] Write contract tests for preview endpoint behavior (supported/unsupported types) in `backend/tests/contract/documents_preview_contract_test.go`
- [ ] T078 [US3] Write unit tests for preview policy + content-type allowlist in `backend/internal/domain/documents/preview_test.go`
- [ ] T079 [US3] Implement preview resolver/allowlist in `backend/internal/domain/documents/preview.go`
- [ ] T080 [US3] Implement preview HTTP handler streaming bytes and setting safe headers in `backend/internal/api/v1/documents_preview.go`

## Frontend

- [ ] T081 [US3] Implement preview panel with safe embedding (e.g., PDF/image) and fallback in `frontend/app/components/PreviewPanel.tsx`
- [ ] T082 [US3] Add e2e smoke: upload previewable file → open detail → preview renders in `frontend/tests/e2e/us3_preview.spec.ts`

---

# Phase 6 — User Story 4 (P2): Manage metadata and folders

**Goal**: User can create/move/rename/delete-empty folders; edit metadata; move documents; conflicts are handled.

**Independent test criteria**:
- Folder create/rename/move/delete-empty works and prevents cycles.
- Document metadata edits persist and reflect in list/detail.
- Audit events emitted for mutations.

## Backend (tests first)

- [ ] T083 [US4] Write contract tests for folder mutations (POST/PATCH/move/DELETE) in `backend/tests/contract/folders_mutation_contract_test.go`
- [ ] T084 [US4] Write unit tests for folder cycle prevention and name conflicts in `backend/internal/domain/folders/mutations_test.go`
- [ ] T085 [US4] Implement folder mutation methods in `backend/internal/domain/folders/mutations.go`
- [ ] T086 [US4] Implement folder mutation handlers in `backend/internal/api/v1/folders_mutations.go`

- [ ] T087 [US4] Write contract tests for document metadata update + ETag conflict (`If-Match`) in `backend/tests/contract/documents_patch_contract_test.go`
- [ ] T088 [US4] Write storage adapter tests for document properties upsert + etag update in `backend/internal/storage/metadata/postgres/documents_properties_test.go`
- [ ] T089 [US4] Implement document metadata update transaction + ETag logic in `backend/internal/storage/metadata/postgres/tx_update_document_metadata.go`
- [ ] T090 [US4] Write unit tests for documents metadata update service (authz, validation, events) in `backend/internal/domain/documents/service_metadata_test.go`
- [ ] T091 [US4] Implement documents metadata update service + domain event emission in `backend/internal/domain/documents/service_metadata.go`
- [ ] T092 [US4] Implement HTTP handler for PATCH document in `backend/internal/api/v1/documents_patch.go`

- [ ] T093 [US4] Write contract tests for document move between folders in `backend/tests/contract/documents_move_contract_test.go`
- [ ] T094 [US4] Implement document move (service + repo) in `backend/internal/domain/documents/service_move.go` and `backend/internal/storage/metadata/postgres/tx_move_document.go`

## Audit + authorization (tests first)

- [ ] T095 [US4] Write audit tests for folder/document mutation event types + redaction of properties in `backend/internal/domain/audit/redaction_rules_test.go`
- [ ] T096 [US4] Implement audit emission for folder/document mutations in `backend/internal/domain/folders/audit_hooks.go` and `backend/internal/domain/documents/audit_hooks.go`
- [ ] T097 [US4] Write authz policy tests for manage-metadata/manage-folders actions in `backend/internal/domain/authz/folders_policy_test.go`

## Frontend

- [ ] T098 [US4] Implement folder management UI actions (create/rename/move/delete-empty) in `frontend/app/components/FolderTree.tsx`
- [ ] T099 [US4] Implement metadata editor (title/tags/properties) in `frontend/app/components/MetadataEditor.tsx`
- [ ] T100 [US4] Add e2e smoke: create folder → upload doc → edit title/tags → verify list updates in `frontend/tests/e2e/us4_manage_metadata_folders.spec.ts`

---

# Final Phase — Polish & Cross-Cutting Concerns

- [ ] T101 Add search-first event subscriber stub + tests (records events for future indexing) in `backend/internal/domain/plugins/indexing_stub_test.go` and `backend/internal/domain/plugins/indexing_stub.go`
- [ ] T102 Add outbox persistence/dispatcher (optional) with adapter tests in `backend/internal/storage/outbox/` and `backend/internal/domain/events/outbox_publisher_test.go`
- [ ] T103 Add rate limiting middleware + contract tests (`RATE_LIMITED`) in `backend/internal/api/middleware/ratelimit.go` and `backend/tests/contract/ratelimit_contract_test.go`
- [ ] T104 Add request size limits for upload + contract tests (`PAYLOAD_TOO_LARGE`) in `backend/internal/api/middleware/limits.go` and `backend/tests/contract/upload_limits_contract_test.go`
- [ ] T105 Add security regression tests: no resource enumeration leaks in error body and timing sanity in `backend/tests/contract/anti_enumeration_test.go`
- [ ] T106 Add audit query endpoint (`GET /audit/events`) + contract/integration tests in `backend/internal/api/v1/audit.go` and `backend/tests/contract/audit_contract_test.go`
- [ ] T107 Add minimal end-to-end dev runner docs + seed data helper in `backend/cmd/dms-seed/main.go` and `specs/001-document-management-mvp/quickstart.md`
- [ ] T108 Ensure quality gates: `go test ./...`, `go test ./... -tags=integration`, and frontend unit/e2e smoke scripts in `backend/Makefile` and `frontend/package.json`

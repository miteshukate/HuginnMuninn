# Phase 0 Research — Document Management MVP

This research consolidates key technical decisions needed to produce a concrete implementation plan aligned with the HuginnMuninn DMS Constitution.

## Decision 1: Deployables and primary tech stack

- **Decision**: Two deployables:
  - **Frontend**: React + TypeScript + Vite + TailwindCSS (SPA)
  - **Backend**: Go API service using Gin, GORM, Postgres
- **Rationale**:
  - Matches the provided architecture overview.
  - Fast iteration for UI (Vite) and consistent component styling (Tailwind).
  - Gin provides a pragmatic HTTP layer; GORM reduces boilerplate for MVP while keeping the domain library-first via repository interfaces.
- **Alternatives considered**:
  - `net/http` + chi: very clean, but deviates from the chosen Gin architecture.
  - sqlc: excellent for typed SQL, but adds schema/query maintenance overhead for MVP compared to GORM.

## Decision 2: Metadata/audit persistence (MVP)

- **Decision**: PostgreSQL for metadata + audit, accessed behind repository/store interfaces.
- **Rationale**:
  - Strong consistency for folder hierarchy, version numbers, and audit append-only semantics.
  - Good ecosystem tooling for migrations and local dev.
- **Alternatives considered**:
  - SQLite: attractive for local-only mode, but production semantics differ; can be added later as another adapter.

## Decision 3: Blob storage abstraction and adapters

- **Decision**:
  - Define a `BlobStore` interface in the backend domain layer.
  - Provide adapters:
    - **Local disk** (dev/test/on-prem simple deployments)
    - **MinIO (S3-compatible)** for object storage semantics
- **Rationale**:
  - Satisfies storage-agnostic requirement while aligning with “MinIO/disk abstraction”.
  - Keeps document streaming off the DB and allows future S3 providers.
- **Alternatives considered**:
  - Store blobs in Postgres large objects: simpler topology, but weaker for large-file streaming and cost.

## Decision 4: Search stack and indexing approach

- **Decision**: OpenSearch as the search engine for metadata/searchable fields, fed by backend-emitted indexing events.
- **Rationale**:
  - Matches the provided architecture overview.
  - Supports future full-text search and filtering while keeping Postgres as source of truth.
  - Constitution “search-first” is addressed by an explicit indexing pipeline and failure modes.
- **Alternatives considered**:
  - Postgres FTS: simpler for MVP, but diverges from OpenSearch target and can become a migration burden.

## Decision 5: Eventing, plugins, and indexing reliability

- **Decision**: Domain event bus abstraction with a minimal in-process implementation plus an **outbox table** for durability.
- **Rationale**:
  - Keeps core library-first while allowing plugins/indexing to subscribe without coupling.
  - Outbox supports retries and prevents losing index events if OpenSearch is down.
- **Alternatives considered**:
  - Direct synchronous indexing calls: simplest, but makes write paths fragile and violates “search-first” reliability expectations.
  - External queue (Kafka/NATS): too heavy for MVP.

## Decision 6: AuthN/AuthZ approach

- **Decision**:
  - AuthN: Bearer token middleware validating tokens via a pluggable verifier (JWT) and a dev mode verifier.
  - AuthZ: centralized policy engine (default deny) with tenant scoping.
- **Rationale**:
  - Matches spec assumptions (external IdP) and constitution security requirements.
- **Alternatives considered**:
  - Ad-hoc checks in handlers: violates centralized authorization.

## Decision 7: API envelope, error codes, and contract tests

- **Decision**: Single JSON response envelope for non-streaming endpoints with a canonical error format + stable codes, plus contract tests.
- **Rationale**:
  - Keeps UI simple and makes backward-compatibility testable.

## Decision 8: Configuration and local dev topology

- **Decision**: Provide configuration via environment variables (12-factor style), with a docker-compose-based local dev stack for Postgres + OpenSearch + MinIO.
- **Rationale**:
  - Minimizes “works on my machine” issues.
  - Makes integration tests repeatable.

## Open items resolved

- **Router/ORM**: Gin + GORM (chosen architecture).
- **Search engine**: OpenSearch.
- **Blob backends**: Local disk + MinIO (S3-compatible).
- **Frontend**: React + TS + Vite + Tailwind.

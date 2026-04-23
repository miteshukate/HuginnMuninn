<!--
Sync Impact Report
- Version change: 0.1.0 → 1.0.0
- Modified principles: placeholder template → concrete DMS principles (8)
- Added sections: Additional Constraints (Security/Storage/Search/etc.), Development Workflow & Quality Gates, Governance details (amendments/versioning/compliance)
- Removed sections: none
- Templates requiring updates:
  - ✅ .specify/templates/plan-template.md (no change needed; constitution check text remains a placeholder intentionally)
  - ✅ .specify/templates/spec-template.md (no change needed)
  - ✅ .specify/templates/tasks-template.md (no change needed; note: its “tests optional” statement may be overridden by this constitution)
- Follow-up TODOs:
  - TODO(RATIFICATION_DATE): initial adoption date unknown; fill in if/when known.
-->

# HuginnMuninn DMS Constitution

## Core Principles

### I. Library-First
Build business logic as small, composable packages with clear APIs.

Non-negotiables:
- New capabilities MUST land in a reusable internal package/module before being wired into an app.
- Libraries MUST be independently testable, documented, and versioned within the repo.
- Public surfaces MUST be minimal (prefer narrow interfaces over broad “utils”).

Rationale: Keeps the system scalable by enforcing separation between domain logic and delivery.

### II. Simplicity-First
Prefer the simplest working design that meets the stated requirements and quality gates.

Non-negotiables:
- Avoid speculative abstractions (YAGNI). Every abstraction MUST justify at least two current call sites.
- Prefer explicit code over magic; prefer standard library over third-party when comparable.
- Performance work MUST be driven by measured bottlenecks (benchmarks/profiles), not intuition.

Rationale: Complexity is the main long-term cost driver in a DMS.

### III. Test-First (Non-negotiable)
Tests define behavior before implementation.

Non-negotiables:
- For user-visible behavior or API contracts: write tests first, see them fail, then implement.
- Contract changes MUST update contract tests and integration tests in the same PR.
- Bug fixes MUST include a regression test.

Rationale: The DMS is highly stateful (documents, permissions, indexing), so correctness needs guardrails.

### IV. API-First
All features are expressed as explicit contracts before UI/CLI integration.

Non-negotiables:
- Every externally-consumable capability MUST have a versioned API contract (REST/JSON or gRPC) with
  documented schemas, error codes, and pagination semantics.
- Backward compatibility is the default. Breaking changes MUST follow the governance process.
- APIs MUST be idempotent where applicable and MUST use stable identifiers.

Rationale: Enables multiple clients, safe evolution, and clearer integration boundaries.

### V. Storage-Agnostic
Domain logic MUST not depend on a specific storage backend.

Non-negotiables:
- All persistence is accessed through repository/adapter interfaces (e.g., DocumentStore, MetadataStore,
  BlobStore). No direct DB/S3/filesystem calls from domain services.
- Storage backends MUST be pluggable and configurable at runtime (at minimum: local/dev + one “real” backend).
- Migrations/compatibility MUST be planned (schema evolution, blob layout changes, reindexing).

Rationale: DMS deployments vary (cloud, on-prem, hybrid); the core must remain portable.

### VI. Search-First
Search and retrieval are first-class, not an afterthought.

Non-negotiables:
- Any feature that changes searchable content MUST define how it updates indexes (sync/async), failure modes,
  and consistency expectations.
- Indexing pipelines MUST be observable (queue depth, indexing lag, error rates) and resumable.
- Queries MUST be designed for pagination, filtering, sorting, and access control constraints.

Rationale: Users judge a DMS by how fast and reliably they can find documents.

### VII. Security-First
Security requirements are mandatory and built in from day one.

Non-negotiables:
- Every request MUST be authenticated and authorized (default-deny).
- Authorization MUST be centralized and auditable (policy checks in one layer, not scattered ad hoc).
- Security events MUST be audit-logged (authn/authz decisions, permission changes, document access, exports,
  deletions, retention actions) with actor, target, timestamp, and outcome.
- Secrets MUST never be logged. Sensitive fields MUST be redacted.

Rationale: Documents often contain sensitive data; the system must be safe by design.

### VIII. Extensibility & Plugins
The system MUST support extensions without forking the core.

Non-negotiables:
- Extensions MUST use stable extension points (interfaces/events/hooks) and MUST NOT patch internal code.
- Plugin boundaries MUST be explicit: capabilities, permissions required, version compatibility.
- Core MUST remain functional without optional plugins.

Rationale: DMS requirements vary heavily across orgs; plugins enable customization while keeping core clean.

## Additional Constraints (DMS-Specific)

### Identity, AuthN/AuthZ, and Tenancy
- The system MUST support tenant isolation (single-tenant and multi-tenant deployments are both valid).
- The authorization model MUST cover: document-level access, folder/collection scoping, and role-based
  administration. Attribute-based rules MAY be added later but MUST remain testable.
- Permissions MUST be evaluated consistently for API, background jobs (indexing), and plugins.

### Audit Logging (Compliance)
- Audit logs MUST be immutable or tamper-evident (append-only storage and integrity protection).
- Audit events MUST include correlation IDs for tracing across services.
- Audit retention MUST be configurable.

### Document Lifecycle
- Documents MUST have stable IDs and immutable content-addressing MAY be used internally.
- Versioning MUST support: upload new revision, retrieve past revisions, and preserve audit history.
- Deletions MUST be explicit and policy-driven (soft-delete vs hard-delete) and MUST be auditable.

### Storage Backends
- Provide a clear split between:
  - Metadata store (structured data)
  - Blob store (binary content)
  - Index store (search engine)
- Backends MUST expose health checks and clear error mapping.

### Search & Indexing
- Index documents with access control in mind (no data leaks through search).
- Index updates MUST be eventually consistent at minimum; any stronger guarantees MUST be explicitly stated
  per endpoint/feature.
- Reindexing MUST be supported (full reindex + partial reindex by document/tenant).

### Reliability & Performance (baseline)
- Any endpoint that returns lists MUST implement pagination.
- Large document operations (upload/download/index) MUST use streaming I/O.
- Background processing MUST be bounded and backpressure-aware.

## Development Workflow & Quality Gates

### Required Quality Gates (per PR)
A PR MUST NOT be merged unless:
- Build passes.
- Unit tests pass.
- Contract tests pass for any touched API schemas.
- Integration tests exist and pass for:
  - authn/authz flows affected by the change
  - indexing/search behavior affected by the change
- Static checks pass (format/lint/typecheck if present in the repo).
- Security review checklist is satisfied for security-sensitive changes (auth, permissions, crypto, storage,
  indexing, plugin execution).

### Definition of Done
- Behavior is covered by tests, and tests demonstrate failure prior to fix/implementation.
- Public APIs are documented (OpenAPI/proto schema + examples).
- Audit events are emitted for security-relevant actions.
- Observability is present: structured logs and basic metrics for operationally significant paths.

### Compatibility Rules
- APIs follow SemVer at the API boundary. Backward incompatible changes require a major bump and a migration
  plan (including data migration and/or reindex strategy).
- Storage changes require explicit compatibility notes (old blobs/metadata/index data).

## Governance

This constitution supersedes other practices in this repository.

Amendments:
- Any change to this constitution MUST be proposed via PR.
- The PR MUST explain: motivation, impact on current work, and whether the change is MAJOR/MINOR/PATCH.
- If the change affects API/storage/search/security behavior, include a migration/rollout plan.

Compliance:
- Reviewers MUST check PRs against these principles and quality gates.
- Violations are allowed only with explicit documentation in the plan/spec for the feature and an approved
  “Complexity Tracking” entry.

Versioning policy:
- **MAJOR**: removes/weakens a non-negotiable principle or redefines governance/quality gates.
- **MINOR**: adds a new principle/section or materially strengthens requirements.
- **PATCH**: clarifies wording without changing meaning.

**Version**: 1.0.0 | **Ratified**: TODO(RATIFICATION_DATE): initial adoption date unknown | **Last Amended**: 2026-04-23

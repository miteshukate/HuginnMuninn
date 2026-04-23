# Phase 1 Data Model — Document Management MVP

This model is implementation-oriented (PostgreSQL backing for MVP) but expressed as entities and invariants so storage adapters can vary.

## Entities

### Tenant
- **Fields**: `id (uuid)`, `name (text)`, `created_at`, `updated_at`
- **Invariants**:
  - Tenant is the top-level isolation boundary.

### User (external identity)
- **Fields**: `id (text|uuid)`, `tenant_id`, `display_name`, `email?`, `roles[]` (derived)
- **Notes**:
  - User records can be cached/denormalized, but auth source is external.

### Folder
- **Fields**: `id (uuid)`, `tenant_id`, `parent_id (uuid|null)`, `name (text)`, `created_at`, `updated_at`
- **Indexes**:
  - Unique: `(tenant_id, parent_id, name)`
- **Validation**:
  - Prevent cycles on move (cannot move into descendant).
  - Root folder exists per tenant: `parent_id = null` and `name = '/'` (or similar sentinel).

### Document
- **Fields**: `id (uuid)`, `tenant_id`, `folder_id`, `title`, `filename`, `content_type`, `size_bytes`, `tag_list (text[])`, `deleted_at?`, `created_at`, `updated_at`, `etag (text|uuid)`
- **Validation**:
  - `title` required.
  - `folder_id` exists and belongs to same tenant.
  - `deleted_at` null for active documents.
- **Searchable fields** (canonical): `title`, `tags`, `properties`.

### DocumentProperty
- **Fields**: `tenant_id`, `document_id`, `key (text)`, `value (text)`, `created_at`, `updated_at`
- **Indexes**:
  - Unique: `(tenant_id, document_id, key)`

### DocumentVersion
- **Fields**: `id (uuid)`, `tenant_id`, `document_id`, `version_number (int)`, `blob_key (text)`, `content_type`, `size_bytes`, `checksum (text)`, `created_at`, `created_by`
- **Indexes**:
  - Unique: `(tenant_id, document_id, version_number)`
- **Validation**:
  - `version_number` starts at 1 and increments by 1.
  - Immutable after creation.

### AuditEvent
- **Fields**: `id (uuid)`, `tenant_id`, `timestamp`, `actor_id`, `actor_type`, `action`, `target_type`, `target_id`, `target_version_id?`, `outcome`, `correlation_id`, `ip_address?`, `user_agent?`, `attributes_json (jsonb)`
- **Invariants**:
  - Append-only: no updates; only inserts.
  - Redaction rules: never store secrets; avoid storing document properties/PII unless explicitly required.

### DomainEvent (outbox; optional but recommended)
- **Fields**: `id (uuid)`, `tenant_id`, `event_type`, `occurred_at`, `correlation_id`, `payload_json (jsonb)`, `published_at?`
- **Purpose**:
  - Supports plugin/indexing subscribers and eventual integration with an external queue.

## Relationships

- `Tenant 1—N Folder`
- `Tenant 1—N Document`
- `Folder 1—N Document`
- `Document 1—N DocumentVersion`
- `Document 1—N DocumentProperty`
- `Tenant 1—N AuditEvent`

## State transitions (MVP)

- Folder move: validate no cycle; update `parent_id`.
- Document upload: create `Document` + `DocumentVersion(1)` + emit `document.created` + `document.version_uploaded`.
- New revision: add `DocumentVersion(n+1)` + update Document `updated_at`, `size_bytes`, `content_type` (latest summary) + emit `document.version_uploaded`.
- Soft delete: set `deleted_at`, stop listing by default + emit `document.deleted`.

## Constraints & edge cases

- Multi-tenant: every query includes `tenant_id`.
- Enumeration safety: for forbidden access, API may return `NOT_FOUND` depending on policy.
- Large uploads/downloads: streaming I/O; store checksum and size.


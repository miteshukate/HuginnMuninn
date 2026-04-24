-- 0001_init.sql — Initial schema for Document Management MVP
-- Run via golang-migrate. Do NOT modify once applied.

BEGIN;

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ─── Folders ────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS folders (
    id         UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id  UUID        NOT NULL,
    parent_id  UUID        REFERENCES folders(id) ON DELETE RESTRICT,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, parent_id, name)
);
CREATE INDEX IF NOT EXISTS idx_folders_tenant_id ON folders(tenant_id);
CREATE INDEX IF NOT EXISTS idx_folders_parent_id ON folders(parent_id);

-- ─── Documents ──────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS documents (
    id           UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id    UUID        NOT NULL,
    folder_id    UUID        NOT NULL REFERENCES folders(id),
    title        TEXT        NOT NULL,
    filename     TEXT        NOT NULL,
    content_type TEXT        NOT NULL DEFAULT 'application/octet-stream',
    size_bytes   BIGINT      NOT NULL DEFAULT 0,
    tag_list     TEXT[]      NOT NULL DEFAULT '{}',
    etag         TEXT        NOT NULL DEFAULT uuid_generate_v4()::TEXT,
    deleted_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_documents_tenant_id  ON documents(tenant_id);
CREATE INDEX IF NOT EXISTS idx_documents_folder_id  ON documents(folder_id);
CREATE INDEX IF NOT EXISTS idx_documents_deleted_at ON documents(deleted_at);

-- ─── Document Versions ──────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS document_versions (
    id             UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id      UUID        NOT NULL,
    document_id    UUID        NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    version_number INT         NOT NULL,
    blob_key       TEXT        NOT NULL,
    content_type   TEXT        NOT NULL,
    size_bytes     BIGINT      NOT NULL,
    checksum       TEXT        NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by     TEXT        NOT NULL,
    UNIQUE (tenant_id, document_id, version_number)
);
CREATE INDEX IF NOT EXISTS idx_doc_versions_document_id ON document_versions(document_id);

-- ─── Document Properties ────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS document_properties (
    tenant_id   UUID        NOT NULL,
    document_id UUID        NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    key         TEXT        NOT NULL,
    value       TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, document_id, key)
);

-- ─── Audit Events ───────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS audit_events (
    id                UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id         UUID        NOT NULL,
    timestamp         TIMESTAMPTZ NOT NULL DEFAULT now(),
    actor_id          TEXT        NOT NULL,
    actor_type        TEXT        NOT NULL,
    action            TEXT        NOT NULL,
    target_type       TEXT        NOT NULL,
    target_id         TEXT        NOT NULL,
    target_version_id TEXT,
    outcome           TEXT        NOT NULL,
    correlation_id    TEXT        NOT NULL,
    ip_address        TEXT,
    user_agent        TEXT,
    attributes_json   JSONB       NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS idx_audit_tenant_id ON audit_events(tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_timestamp  ON audit_events(timestamp);

-- ─── Domain Events (Outbox) ─────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS domain_events (
    id             UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id      UUID        NOT NULL,
    event_type     TEXT        NOT NULL,
    occurred_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    correlation_id TEXT        NOT NULL,
    payload_json   JSONB       NOT NULL DEFAULT '{}',
    published_at   TIMESTAMPTZ,
    failed_at      TIMESTAMPTZ,
    fail_reason    TEXT,
    retry_count    INT         NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_domain_events_unpublished ON domain_events(occurred_at)
    WHERE published_at IS NULL AND failed_at IS NULL;

COMMIT;


package repo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
)

// ErrNotFound is returned when a record is not found.
var ErrNotFound = errors.New("not found")

// FolderRepository defines data access for folders.
type FolderRepository interface {
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Folder, error)
	GetRoot(ctx context.Context, tenantID uuid.UUID) (*models.Folder, error)
	ListChildren(ctx context.Context, tenantID, parentID uuid.UUID) ([]models.Folder, error)
	Create(ctx context.Context, f *models.Folder) error
	Update(ctx context.Context, f *models.Folder) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
}

// DocumentRepository defines data access for documents.
type DocumentRepository interface {
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Document, error)
	ListByFolder(ctx context.Context, tenantID, folderID uuid.UUID, page, pageSize int) ([]models.Document, int64, error)
	Create(ctx context.Context, d *models.Document) error
	Update(ctx context.Context, d *models.Document) error
	SoftDelete(ctx context.Context, tenantID, id uuid.UUID, deletedAt time.Time) error
}

// VersionRepository defines data access for document versions.
type VersionRepository interface {
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.DocumentVersion, error)
	ListByDocument(ctx context.Context, tenantID, docID uuid.UUID, page, pageSize int) ([]models.DocumentVersion, int64, error)
	Create(ctx context.Context, v *models.DocumentVersion) error
	MaxVersionNumber(ctx context.Context, tenantID, docID uuid.UUID) (int, error)
}

// PropertyRepository defines data access for document properties.
type PropertyRepository interface {
	ListByDocument(ctx context.Context, tenantID, docID uuid.UUID) ([]models.DocumentProperty, error)
	Upsert(ctx context.Context, p *models.DocumentProperty) error
	Delete(ctx context.Context, tenantID, docID uuid.UUID, key string) error
	ReplaceAll(ctx context.Context, tenantID, docID uuid.UUID, props []models.DocumentProperty) error
}

// AuditRepository defines data access for audit events.
type AuditRepository interface {
	Create(ctx context.Context, e *models.AuditEvent) error
	List(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.AuditEvent, int64, error)
}

// OutboxRepository defines data access for domain events (outbox).
type OutboxRepository interface {
	Enqueue(ctx context.Context, e *models.DomainEvent) error
	PollPending(ctx context.Context, limit int) ([]models.DomainEvent, error)
	MarkPublished(ctx context.Context, id uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, reason string) error
}

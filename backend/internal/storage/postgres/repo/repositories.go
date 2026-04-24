package repo

import (
	"context"
	"fmt"
	"time"

	"errors"

	"github.com/google/uuid"
	domrepo "github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
	"gorm.io/gorm"
)

// ─── Folder ──────────────────────────────────────────────────────────────────

type folderRepo struct{ db *gorm.DB }

func NewFolderRepository(db *gorm.DB) domrepo.FolderRepository { return &folderRepo{db: db} }

func (r *folderRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Folder, error) {
	var f models.Folder
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&f).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domrepo.ErrNotFound
	}
	return &f, err
}

func (r *folderRepo) GetRoot(ctx context.Context, tenantID uuid.UUID) (*models.Folder, error) {
	var f models.Folder
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND parent_id IS NULL AND name = '/'", tenantID).First(&f).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domrepo.ErrNotFound
	}
	return &f, err
}

func (r *folderRepo) ListChildren(ctx context.Context, tenantID, parentID uuid.UUID) ([]models.Folder, error) {
	var fs []models.Folder
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND parent_id = ?", tenantID, parentID).Order("name").Find(&fs).Error
	return fs, err
}

func (r *folderRepo) Create(ctx context.Context, f *models.Folder) error {
	return r.db.WithContext(ctx).Create(f).Error
}

func (r *folderRepo) Update(ctx context.Context, f *models.Folder) error {
	return r.db.WithContext(ctx).Save(f).Error
}

func (r *folderRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&models.Folder{}).Error
}

// ─── Document ────────────────────────────────────────────────────────────────

type documentRepo struct{ db *gorm.DB }

func NewDocumentRepository(db *gorm.DB) domrepo.DocumentRepository { return &documentRepo{db: db} }

func (r *documentRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Document, error) {
	var d models.Document
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, id).First(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domrepo.ErrNotFound
	}
	return &d, err
}

func (r *documentRepo) ListByFolder(ctx context.Context, tenantID, folderID uuid.UUID, page, pageSize int) ([]models.Document, int64, error) {
	var docs []models.Document
	var total int64
	q := r.db.WithContext(ctx).Model(&models.Document{}).Where("tenant_id = ? AND folder_id = ? AND deleted_at IS NULL", tenantID, folderID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	err := q.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&docs).Error
	return docs, total, err
}

func (r *documentRepo) Create(ctx context.Context, d *models.Document) error {
	return r.db.WithContext(ctx).Create(d).Error
}

func (r *documentRepo) Update(ctx context.Context, d *models.Document) error {
	return r.db.WithContext(ctx).Save(d).Error
}

func (r *documentRepo) SoftDelete(ctx context.Context, tenantID, id uuid.UUID, deletedAt time.Time) error {
	return r.db.WithContext(ctx).Model(&models.Document{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Update("deleted_at", deletedAt).Error
}

// ─── DocumentVersion ─────────────────────────────────────────────────────────

type versionRepo struct{ db *gorm.DB }

func NewVersionRepository(db *gorm.DB) domrepo.VersionRepository { return &versionRepo{db: db} }

func (r *versionRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.DocumentVersion, error) {
	var v models.DocumentVersion
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domrepo.ErrNotFound
	}
	return &v, err
}

func (r *versionRepo) ListByDocument(ctx context.Context, tenantID, docID uuid.UUID, page, pageSize int) ([]models.DocumentVersion, int64, error) {
	var versions []models.DocumentVersion
	var total int64
	q := r.db.WithContext(ctx).Model(&models.DocumentVersion{}).Where("tenant_id = ? AND document_id = ?", tenantID, docID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	err := q.Order("version_number DESC").Offset(offset).Limit(pageSize).Find(&versions).Error
	return versions, total, err
}

func (r *versionRepo) Create(ctx context.Context, v *models.DocumentVersion) error {
	return r.db.WithContext(ctx).Create(v).Error
}

func (r *versionRepo) MaxVersionNumber(ctx context.Context, tenantID, docID uuid.UUID) (int, error) {
	var max int
	err := r.db.WithContext(ctx).Model(&models.DocumentVersion{}).
		Where("tenant_id = ? AND document_id = ?", tenantID, docID).
		Select("COALESCE(MAX(version_number), 0)").Scan(&max).Error
	return max, err
}

// ─── DocumentProperty ────────────────────────────────────────────────────────

type propertyRepo struct{ db *gorm.DB }

func NewPropertyRepository(db *gorm.DB) domrepo.PropertyRepository { return &propertyRepo{db: db} }

func (r *propertyRepo) ListByDocument(ctx context.Context, tenantID, docID uuid.UUID) ([]models.DocumentProperty, error) {
	var props []models.DocumentProperty
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND document_id = ?", tenantID, docID).Find(&props).Error
	return props, err
}

func (r *propertyRepo) Upsert(ctx context.Context, p *models.DocumentProperty) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *propertyRepo) Delete(ctx context.Context, tenantID, docID uuid.UUID, key string) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND document_id = ? AND key = ?", tenantID, docID, key).Delete(&models.DocumentProperty{}).Error
}

func (r *propertyRepo) ReplaceAll(ctx context.Context, tenantID, docID uuid.UUID, props []models.DocumentProperty) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND document_id = ?", tenantID, docID).Delete(&models.DocumentProperty{}).Error; err != nil {
			return err
		}
		for i := range props {
			if err := tx.Create(&props[i]).Error; err != nil {
				return fmt.Errorf("create property %q: %w", props[i].Key, err)
			}
		}
		return nil
	})
}

// ─── AuditEvent ──────────────────────────────────────────────────────────────

type auditRepo struct{ db *gorm.DB }

func NewAuditRepository(db *gorm.DB) domrepo.AuditRepository { return &auditRepo{db: db} }

func (r *auditRepo) Create(ctx context.Context, e *models.AuditEvent) error {
	return r.db.WithContext(ctx).Create(e).Error
}

func (r *auditRepo) List(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.AuditEvent, int64, error) {
	var events []models.AuditEvent
	var total int64
	q := r.db.WithContext(ctx).Model(&models.AuditEvent{}).Where("tenant_id = ?", tenantID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	err := q.Order("timestamp DESC").Offset(offset).Limit(pageSize).Find(&events).Error
	return events, total, err
}

// ─── OutboxRepository ────────────────────────────────────────────────────────

type outboxRepo struct{ db *gorm.DB }

func NewOutboxRepository(db *gorm.DB) domrepo.OutboxRepository { return &outboxRepo{db: db} }

func (r *outboxRepo) Enqueue(ctx context.Context, e *models.DomainEvent) error {
	return r.db.WithContext(ctx).Create(e).Error
}

func (r *outboxRepo) PollPending(ctx context.Context, limit int) ([]models.DomainEvent, error) {
	var events []models.DomainEvent
	err := r.db.WithContext(ctx).
		Where("published_at IS NULL AND failed_at IS NULL").
		Order("occurred_at").
		Limit(limit).
		Find(&events).Error
	return events, err
}

func (r *outboxRepo) MarkPublished(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.DomainEvent{}).Where("id = ?", id).Update("published_at", now).Error
}

func (r *outboxRepo) MarkFailed(ctx context.Context, id uuid.UUID, reason string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.DomainEvent{}).Where("id = ?", id).Updates(map[string]interface{}{
		"failed_at":   now,
		"fail_reason": reason,
		"retry_count": gorm.Expr("retry_count + 1"),
	}).Error
}

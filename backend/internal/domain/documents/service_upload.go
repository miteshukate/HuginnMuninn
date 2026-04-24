package documents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	"github.com/huginnmuninn/dms/internal/domain/events"
	"github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/storage/blob"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
	"github.com/lib/pq"
)

// UploadService handles document creation and new-version uploads.
type UploadService struct {
	docRepo    repo.DocumentRepository
	verRepo    repo.VersionRepository
	outboxRepo repo.OutboxRepository
	blobStore  blob.BlobStore
	authorizer authz.Authorizer
}

// NewUploadService creates an UploadService.
func NewUploadService(docRepo repo.DocumentRepository, verRepo repo.VersionRepository, outboxRepo repo.OutboxRepository, blobStore blob.BlobStore, authorizer authz.Authorizer) *UploadService {
	return &UploadService{
		docRepo:    docRepo,
		verRepo:    verRepo,
		outboxRepo: outboxRepo,
		blobStore:  blobStore,
		authorizer: authorizer,
	}
}

// UploadParams holds the parameters for a new document upload.
type UploadParams struct {
	FolderID    uuid.UUID
	Title       string
	Filename    string
	ContentType string
	Tags        []string
	Properties  map[string]string
	Body        io.Reader
	Size        int64 // -1 if unknown
}

// Upload creates a new document with version 1.
func (s *UploadService) Upload(ctx context.Context, principal *authz.Principal, correlationID string, p UploadParams) (*models.Document, *models.DocumentVersion, error) {
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionDocumentCreate, authz.Resource{
		Type: authz.ResourceDocument, TenantID: principal.TenantID.String(),
	}); authzErr != nil {
		return nil, nil, authzErr
	}

	docID := uuid.New()
	verID := uuid.New()
	blobKey := blob.BlobKey(principal.TenantID.String(), docID.String(), verID.String())

	// Stream through SHA-256 hasher to compute checksum.
	pr, pw := io.Pipe()
	h := sha256.New()
	go func() {
		_, err := io.Copy(io.MultiWriter(pw, h), p.Body)
		pw.CloseWithError(err)
	}()

	blobInfo, err := s.blobStore.Put(ctx, blobKey, pr, blob.PutOptions{
		ContentType: p.ContentType,
		Size:        p.Size,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("blob put: %w", err)
	}
	if blobInfo.Checksum == "" {
		blobInfo.Checksum = hex.EncodeToString(h.Sum(nil))
	}

	now := time.Now()
	tagList := p.Tags
	if tagList == nil {
		tagList = []string{}
	}

	doc := &models.Document{
		ID:          docID,
		TenantID:    principal.TenantID,
		FolderID:    p.FolderID,
		Title:       p.Title,
		Filename:    p.Filename,
		ContentType: p.ContentType,
		SizeBytes:   blobInfo.Size,
		TagList:     pq.StringArray(tagList),
		Etag:        uuid.New().String(),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.docRepo.Create(ctx, doc); err != nil {
		return nil, nil, fmt.Errorf("create document: %w", err)
	}

	ver := &models.DocumentVersion{
		ID:            verID,
		TenantID:      principal.TenantID,
		DocumentID:    docID,
		VersionNumber: 1,
		BlobKey:       blobKey,
		ContentType:   p.ContentType,
		SizeBytes:     blobInfo.Size,
		Checksum:      blobInfo.Checksum,
		CreatedAt:     now,
		CreatedBy:     principal.ID,
	}
	if err := s.verRepo.Create(ctx, ver); err != nil {
		return nil, nil, fmt.Errorf("create document version: %w", err)
	}

	// Enqueue outbox event.
	_ = s.enqueueEvent(ctx, principal.TenantID.String(), correlationID, events.EventDocumentCreated, events.DocumentCreatedPayload{
		TenantID:   principal.TenantID.String(),
		DocumentID: docID.String(),
		FolderID:   p.FolderID.String(),
		Title:      p.Title,
		Filename:   p.Filename,
	})

	return doc, ver, nil
}

// AddVersion creates a new version of an existing document.
func (s *UploadService) AddVersion(ctx context.Context, principal *authz.Principal, correlationID string, docID uuid.UUID, p UploadParams) (*models.Document, *models.DocumentVersion, error) {
	doc, err := s.docRepo.GetByID(ctx, principal.TenantID, docID)
	if err != nil {
		return nil, nil, err
	}
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionDocumentUpdate, authz.Resource{
		Type: authz.ResourceDocument, TenantID: doc.TenantID.String(), ID: doc.ID.String(),
	}); authzErr != nil {
		return nil, nil, authzErr
	}

	maxVer, err := s.verRepo.MaxVersionNumber(ctx, principal.TenantID, docID)
	if err != nil {
		return nil, nil, err
	}
	nextVer := maxVer + 1
	verID := uuid.New()
	blobKey := blob.BlobKey(principal.TenantID.String(), docID.String(), verID.String())

	pr, pw := io.Pipe()
	h := sha256.New()
	go func() {
		_, err := io.Copy(io.MultiWriter(pw, h), p.Body)
		pw.CloseWithError(err)
	}()

	blobInfo, err := s.blobStore.Put(ctx, blobKey, pr, blob.PutOptions{
		ContentType: p.ContentType,
		Size:        p.Size,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("blob put: %w", err)
	}
	if blobInfo.Checksum == "" {
		blobInfo.Checksum = hex.EncodeToString(h.Sum(nil))
	}

	ver := &models.DocumentVersion{
		ID:            verID,
		TenantID:      principal.TenantID,
		DocumentID:    docID,
		VersionNumber: nextVer,
		BlobKey:       blobKey,
		ContentType:   p.ContentType,
		SizeBytes:     blobInfo.Size,
		Checksum:      blobInfo.Checksum,
		CreatedAt:     time.Now(),
		CreatedBy:     principal.ID,
	}
	if err := s.verRepo.Create(ctx, ver); err != nil {
		return nil, nil, fmt.Errorf("create version: %w", err)
	}

	// Update document summary fields.
	doc.ContentType = p.ContentType
	doc.SizeBytes = blobInfo.Size
	doc.UpdatedAt = time.Now()
	doc.Etag = uuid.New().String()
	if err := s.docRepo.Update(ctx, doc); err != nil {
		return nil, nil, fmt.Errorf("update document: %w", err)
	}

	_ = s.enqueueEvent(ctx, principal.TenantID.String(), correlationID, events.EventDocumentVersionUploaded, events.DocumentVersionUploadedPayload{
		TenantID:      principal.TenantID.String(),
		DocumentID:    docID.String(),
		VersionID:     verID.String(),
		VersionNumber: nextVer,
		BlobKey:       blobKey,
	})

	return doc, ver, nil
}

func (s *UploadService) enqueueEvent(ctx context.Context, tenantID, correlationID, eventType string, payload interface{}) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	tid, err := uuid.Parse(tenantID)
	if err != nil {
		return err
	}
	return s.outboxRepo.Enqueue(ctx, &models.DomainEvent{
		ID:            uuid.New(),
		TenantID:      tid,
		EventType:     eventType,
		OccurredAt:    time.Now(),
		CorrelationID: correlationID,
		PayloadJSON:   b,
	})
}

package documents

import (
	"context"

	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	"github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
)

// ReadService handles document read operations.
type ReadService struct {
	docRepo    repo.DocumentRepository
	propRepo   repo.PropertyRepository
	verRepo    repo.VersionRepository
	authorizer authz.Authorizer
}

// NewReadService creates a document ReadService.
func NewReadService(docRepo repo.DocumentRepository, propRepo repo.PropertyRepository, verRepo repo.VersionRepository, authorizer authz.Authorizer) *ReadService {
	return &ReadService{docRepo: docRepo, propRepo: propRepo, verRepo: verRepo, authorizer: authorizer}
}

// GetByID returns a document by ID with authz check.
func (s *ReadService) GetByID(ctx context.Context, principal *authz.Principal, id uuid.UUID) (*models.Document, error) {
	doc, err := s.docRepo.GetByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, err
	}
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionDocumentRead, authz.Resource{
		Type:     authz.ResourceDocument,
		TenantID: doc.TenantID.String(),
		ID:       doc.ID.String(),
	}); authzErr != nil {
		return nil, authzErr
	}
	return doc, nil
}

// ListByFolder returns paginated documents in a folder.
func (s *ReadService) ListByFolder(ctx context.Context, principal *authz.Principal, folderID uuid.UUID, page, pageSize int) ([]models.Document, int64, error) {
	// Authz: must have folder read
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionFolderRead, authz.Resource{
		Type: authz.ResourceFolder, TenantID: principal.TenantID.String(), ID: folderID.String(),
	}); authzErr != nil {
		return nil, 0, authzErr
	}
	return s.docRepo.ListByFolder(ctx, principal.TenantID, folderID, page, pageSize)
}

// GetProperties returns properties for a document.
func (s *ReadService) GetProperties(ctx context.Context, principal *authz.Principal, docID uuid.UUID) ([]models.DocumentProperty, error) {
	if _, err := s.GetByID(ctx, principal, docID); err != nil {
		return nil, err
	}
	return s.propRepo.ListByDocument(ctx, principal.TenantID, docID)
}

// ListVersions returns paginated versions for a document.
func (s *ReadService) ListVersions(ctx context.Context, principal *authz.Principal, docID uuid.UUID, page, pageSize int) ([]models.DocumentVersion, int64, error) {
	if _, err := s.GetByID(ctx, principal, docID); err != nil {
		return nil, 0, err
	}
	return s.verRepo.ListByDocument(ctx, principal.TenantID, docID, page, pageSize)
}

package folders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	"github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
)

// Service handles folder read operations.
type Service struct {
	folderRepo repo.FolderRepository
	authorizer authz.Authorizer
}

// New creates a folder Service.
func New(folderRepo repo.FolderRepository, authorizer authz.Authorizer) *Service {
	return &Service{folderRepo: folderRepo, authorizer: authorizer}
}

// GetRoot returns the root folder for the principal's tenant.
func (s *Service) GetRoot(ctx context.Context, principal *authz.Principal) (*models.Folder, error) {
	folder, err := s.folderRepo.GetRoot(ctx, principal.TenantID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			// Auto-create root folder on first access.
			folder = &models.Folder{
				ID:       uuid.New(),
				TenantID: principal.TenantID,
				Name:     "/",
			}
			if createErr := s.folderRepo.Create(ctx, folder); createErr != nil {
				return nil, fmt.Errorf("create root folder: %w", createErr)
			}
			return folder, nil
		}
		return nil, err
	}
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionFolderRead, authz.Resource{
		Type:     authz.ResourceFolder,
		TenantID: folder.TenantID.String(),
		ID:       folder.ID.String(),
	}); authzErr != nil {
		return nil, authzErr
	}
	return folder, nil
}

// GetByID returns a folder by ID with authz check.
func (s *Service) GetByID(ctx context.Context, principal *authz.Principal, id uuid.UUID) (*models.Folder, error) {
	folder, err := s.folderRepo.GetByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, err
	}
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionFolderRead, authz.Resource{
		Type:     authz.ResourceFolder,
		TenantID: folder.TenantID.String(),
		ID:       folder.ID.String(),
	}); authzErr != nil {
		return nil, authzErr
	}
	return folder, nil
}

// ListChildren returns child folders for a given folder.
func (s *Service) ListChildren(ctx context.Context, principal *authz.Principal, parentID uuid.UUID) ([]models.Folder, error) {
	// Verify parent exists and principal has access.
	if _, err := s.GetByID(ctx, principal, parentID); err != nil {
		return nil, err
	}
	return s.folderRepo.ListChildren(ctx, principal.TenantID, parentID)
}

// MutationService handles folder mutations.
type MutationService struct {
	folderRepo repo.FolderRepository
	authorizer authz.Authorizer
}

// NewMutationService creates a folder MutationService.
func NewMutationService(folderRepo repo.FolderRepository, authorizer authz.Authorizer) *MutationService {
	return &MutationService{folderRepo: folderRepo, authorizer: authorizer}
}

// Create creates a new folder under the given parent.
func (s *MutationService) Create(ctx context.Context, principal *authz.Principal, parentID uuid.UUID, name string) (*models.Folder, error) {
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionFolderCreate, authz.Resource{
		Type: authz.ResourceFolder, TenantID: principal.TenantID.String(),
	}); authzErr != nil {
		return nil, authzErr
	}
	f := &models.Folder{
		ID:       uuid.New(),
		TenantID: principal.TenantID,
		ParentID: &parentID,
		Name:     name,
	}
	if err := s.folderRepo.Create(ctx, f); err != nil {
		return nil, fmt.Errorf("create folder: %w", err)
	}
	return f, nil
}

// Rename renames a folder.
func (s *MutationService) Rename(ctx context.Context, principal *authz.Principal, id uuid.UUID, name string) (*models.Folder, error) {
	f, err := s.folderRepo.GetByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, err
	}
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionFolderUpdate, authz.Resource{
		Type: authz.ResourceFolder, TenantID: f.TenantID.String(), ID: f.ID.String(),
	}); authzErr != nil {
		return nil, authzErr
	}
	f.Name = name
	f.UpdatedAt = time.Now()
	if err := s.folderRepo.Update(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

// Move moves a folder to a new parent, checking for cycles.
func (s *MutationService) Move(ctx context.Context, principal *authz.Principal, id, newParentID uuid.UUID) (*models.Folder, error) {
	f, err := s.folderRepo.GetByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, err
	}
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionFolderMove, authz.Resource{
		Type: authz.ResourceFolder, TenantID: f.TenantID.String(), ID: f.ID.String(),
	}); authzErr != nil {
		return nil, authzErr
	}
	// Cycle prevention: check that newParentID is not a descendant of id.
	if err := s.checkNoCycle(ctx, principal.TenantID, id, newParentID); err != nil {
		return nil, err
	}
	f.ParentID = &newParentID
	f.UpdatedAt = time.Now()
	if err := s.folderRepo.Update(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *MutationService) checkNoCycle(ctx context.Context, tenantID, folderID, candidateParentID uuid.UUID) error {
	// Walk up from candidateParentID; if we encounter folderID, it's a cycle.
	current := candidateParentID
	for {
		if current == folderID {
			return errors.New("cannot move a folder into its own descendant")
		}
		f, err := s.folderRepo.GetByID(ctx, tenantID, current)
		if err != nil {
			return nil // Reached end of tree
		}
		if f.ParentID == nil {
			return nil // Reached root
		}
		current = *f.ParentID
	}
}

// Delete deletes an empty folder.
func (s *MutationService) Delete(ctx context.Context, principal *authz.Principal, id uuid.UUID) error {
	f, err := s.folderRepo.GetByID(ctx, principal.TenantID, id)
	if err != nil {
		return err
	}
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionFolderDelete, authz.Resource{
		Type: authz.ResourceFolder, TenantID: f.TenantID.String(), ID: f.ID.String(),
	}); authzErr != nil {
		return authzErr
	}
	// Ensure no child folders.
	children, err := s.folderRepo.ListChildren(ctx, principal.TenantID, id)
	if err != nil {
		return err
	}
	if len(children) > 0 {
		return errors.New("cannot delete non-empty folder")
	}
	return s.folderRepo.Delete(ctx, principal.TenantID, id)
}

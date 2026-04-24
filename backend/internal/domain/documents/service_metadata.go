package documents

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	"github.com/huginnmuninn/dms/internal/domain/events"
	"github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
	"github.com/lib/pq"
)

// MetadataService handles document metadata updates.
type MetadataService struct {
	docRepo    repo.DocumentRepository
	propRepo   repo.PropertyRepository
	outboxRepo repo.OutboxRepository
	authorizer authz.Authorizer
}

// NewMetadataService creates a MetadataService.
func NewMetadataService(docRepo repo.DocumentRepository, propRepo repo.PropertyRepository, outboxRepo repo.OutboxRepository, authorizer authz.Authorizer) *MetadataService {
	return &MetadataService{docRepo: docRepo, propRepo: propRepo, outboxRepo: outboxRepo, authorizer: authorizer}
}

// UpdateParams holds fields for a metadata patch.
type UpdateParams struct {
	Title      *string
	Tags       *[]string
	Properties *map[string]string
	// IfMatch: ETag value for optimistic concurrency; empty means LWW.
	IfMatch string
}

// ErrConflict is returned when If-Match header does not match current ETag.
var ErrConflict = fmt.Errorf("etag mismatch: conflict")

// Update applies metadata changes to a document.
func (s *MetadataService) Update(ctx context.Context, principal *authz.Principal, correlationID string, docID uuid.UUID, params UpdateParams) (*models.Document, error) {
	doc, err := s.docRepo.GetByID(ctx, principal.TenantID, docID)
	if err != nil {
		return nil, err
	}
	if authzErr := s.authorizer.Authorize(ctx, principal, authz.ActionDocumentUpdate, authz.Resource{
		Type: authz.ResourceDocument, TenantID: doc.TenantID.String(), ID: doc.ID.String(),
	}); authzErr != nil {
		return nil, authzErr
	}

	// Optimistic concurrency check.
	if params.IfMatch != "" && params.IfMatch != doc.Etag {
		return nil, ErrConflict
	}

	changed := false
	if params.Title != nil {
		doc.Title = *params.Title
		changed = true
	}
	if params.Tags != nil {
		doc.TagList = pq.StringArray(*params.Tags)
		changed = true
	}
	if params.Properties != nil {
		props := make([]models.DocumentProperty, 0, len(*params.Properties))
		for k, v := range *params.Properties {
			props = append(props, models.DocumentProperty{
				TenantID:   principal.TenantID,
				DocumentID: docID,
				Key:        k,
				Value:      v,
			})
		}
		if err := s.propRepo.ReplaceAll(ctx, principal.TenantID, docID, props); err != nil {
			return nil, fmt.Errorf("replace properties: %w", err)
		}
		changed = true
	}

	if changed {
		doc.Etag = uuid.New().String()
		doc.UpdatedAt = time.Now()
		if err := s.docRepo.Update(ctx, doc); err != nil {
			return nil, fmt.Errorf("update document: %w", err)
		}
		_ = s.enqueueEvent(ctx, principal.TenantID.String(), correlationID, events.EventDocumentMetadataUpdated, events.DocumentMetadataUpdatedPayload{
			TenantID:   principal.TenantID.String(),
			DocumentID: docID.String(),
		})
	}
	return doc, nil
}

func (s *MetadataService) enqueueEvent(ctx context.Context, tenantID, correlationID, eventType string, payload interface{}) error {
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

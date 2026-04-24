package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/search/opensearch"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// Worker polls the outbox table and publishes events.
type Worker struct {
	outboxRepo   repo.OutboxRepository
	docRepo      repo.DocumentRepository
	propRepo     repo.PropertyRepository
	indexer      opensearch.Indexer
	db           *gorm.DB
	pollInterval time.Duration
	batchSize    int
}

// NewWorker creates a new outbox worker.
func NewWorker(outbox repo.OutboxRepository, docRepo repo.DocumentRepository, propRepo repo.PropertyRepository, indexer opensearch.Indexer, pollInterval time.Duration, batchSize int) *Worker {
	return &Worker{
		outboxRepo:   outbox,
		docRepo:      docRepo,
		propRepo:     propRepo,
		indexer:      indexer,
		pollInterval: pollInterval,
		batchSize:    batchSize,
	}
}

// Run starts the worker loop. Blocks until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := w.processBatch(ctx); err != nil {
				log.Error().Err(err).Msg("outbox worker batch error")
			}
		}
	}
}

func (w *Worker) processBatch(ctx context.Context) error {
	events, err := w.outboxRepo.PollPending(ctx, w.batchSize)
	if err != nil {
		return fmt.Errorf("poll pending: %w", err)
	}
	for _, e := range events {
		if err := w.processEvent(ctx, e); err != nil {
			log.Error().Err(err).Str("event_id", e.ID.String()).Str("event_type", e.EventType).Msg("failed to process event")
			_ = w.outboxRepo.MarkFailed(ctx, e.ID, err.Error())
		} else {
			_ = w.outboxRepo.MarkPublished(ctx, e.ID)
		}
	}
	return nil
}

func (w *Worker) processEvent(ctx context.Context, e models.DomainEvent) error {
	switch e.EventType {
	case "document.created", "document.metadata_updated", "document.version_uploaded":
		return w.indexDocument(ctx, e)
	case "document.deleted":
		var payload struct {
			TenantID   string `json:"tenant_id"`
			DocumentID string `json:"document_id"`
		}
		if err := json.Unmarshal(e.PayloadJSON, &payload); err != nil {
			return fmt.Errorf("unmarshal payload: %w", err)
		}
		return w.indexer.Delete(ctx, payload.TenantID, payload.DocumentID)
	default:
		log.Debug().Str("event_type", e.EventType).Msg("unhandled event type; skipping")
		return nil
	}
}

func (w *Worker) indexDocument(ctx context.Context, e models.DomainEvent) error {
	var payload struct {
		TenantID   string `json:"tenant_id"`
		DocumentID string `json:"document_id"`
	}
	if err := json.Unmarshal(e.PayloadJSON, &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}
	tenantID, err := uuid.Parse(payload.TenantID)
	if err != nil {
		return fmt.Errorf("parse tenant_id: %w", err)
	}
	docID, err := uuid.Parse(payload.DocumentID)
	if err != nil {
		return fmt.Errorf("parse document_id: %w", err)
	}

	doc, err := w.docRepo.GetByID(ctx, tenantID, docID)
	if err != nil {
		return fmt.Errorf("get document: %w", err)
	}
	props, err := w.propRepo.ListByDocument(ctx, tenantID, docID)
	if err != nil {
		return fmt.Errorf("list properties: %w", err)
	}
	propsMap := make(map[string]string, len(props))
	for _, p := range props {
		propsMap[p.Key] = p.Value
	}

	return w.indexer.Index(ctx, opensearch.DocumentIndex{
		TenantID:    doc.TenantID.String(),
		DocumentID:  doc.ID.String(),
		FolderID:    doc.FolderID.String(),
		Title:       doc.Title,
		Filename:    doc.Filename,
		Tags:        doc.TagList,
		Properties:  propsMap,
		ContentType: doc.ContentType,
		SizeBytes:   doc.SizeBytes,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
		DeletedAt:   doc.DeletedAt,
	})
}

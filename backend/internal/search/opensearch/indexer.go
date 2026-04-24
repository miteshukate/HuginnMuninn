package opensearch

import (
	"context"
	"time"
)

// DocumentIndex is the OpenSearch document shape for the dms-documents-v1 index.
type DocumentIndex struct {
	TenantID    string            `json:"tenant_id"`
	DocumentID  string            `json:"document_id"`
	FolderID    string            `json:"folder_id"`
	Title       string            `json:"title"`
	Filename    string            `json:"filename"`
	Tags        []string          `json:"tags"`
	Properties  map[string]string `json:"properties,omitempty"`
	ContentType string            `json:"content_type"`
	SizeBytes   int64             `json:"size_bytes"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	DeletedAt   *time.Time        `json:"deleted_at,omitempty"`
}

// Indexer exposes document indexing operations.
type Indexer interface {
	Index(ctx context.Context, doc DocumentIndex) error
	Delete(ctx context.Context, tenantID, documentID string) error
}

type indexer struct{ client *Client }

// NewIndexer creates an Indexer backed by the given Client.
func NewIndexer(client *Client) Indexer { return &indexer{client: client} }

func (i *indexer) Index(ctx context.Context, doc DocumentIndex) error {
	return i.client.IndexDocument(ctx, doc.DocumentID, doc)
}

func (i *indexer) Delete(ctx context.Context, tenantID, documentID string) error {
	return i.client.DeleteDocument(ctx, documentID)
}

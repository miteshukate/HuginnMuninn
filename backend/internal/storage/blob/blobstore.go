package blob

import (
	"context"
	"io"
)

// BlobInfo holds metadata about a stored blob.
type BlobInfo struct {
	Key         string
	Size        int64
	ContentType string
	Checksum    string // SHA-256 hex
	ETag        string
}

// PutOptions contains options for storing a blob.
type PutOptions struct {
	ContentType string
	Size        int64 // hint; -1 if unknown
}

// BlobStore defines the storage interface for binary objects.
type BlobStore interface {
	// Put stores a blob under the given key, reading from r.
	Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (BlobInfo, error)
	// Get retrieves a blob by key. Caller must close the returned reader.
	Get(ctx context.Context, key string) (io.ReadCloser, BlobInfo, error)
	// Delete removes a blob by key.
	Delete(ctx context.Context, key string) error
	// Health checks the storage backend connectivity.
	Health(ctx context.Context) error
}

// BlobKey returns the canonical key for a document version.
func BlobKey(tenantID, documentID, versionID string) string {
	return "tenants/" + tenantID + "/documents/" + documentID + "/versions/" + versionID
}

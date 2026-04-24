package events

// Event types emitted by domain services to the outbox.
const (
	EventDocumentCreated         = "document.created"
	EventDocumentVersionUploaded = "document.version_uploaded"
	EventDocumentMetadataUpdated = "document.metadata_updated"
	EventDocumentDeleted         = "document.deleted"
	EventFolderCreated           = "folder.created"
	EventFolderMoved             = "folder.moved"
	EventFolderDeleted           = "folder.deleted"
)

// DocumentCreatedPayload is the payload for document.created events.
type DocumentCreatedPayload struct {
	TenantID   string `json:"tenant_id"`
	DocumentID string `json:"document_id"`
	FolderID   string `json:"folder_id"`
	Title      string `json:"title"`
	Filename   string `json:"filename"`
}

// DocumentVersionUploadedPayload is the payload for document.version_uploaded events.
type DocumentVersionUploadedPayload struct {
	TenantID      string `json:"tenant_id"`
	DocumentID    string `json:"document_id"`
	VersionID     string `json:"version_id"`
	VersionNumber int    `json:"version_number"`
	BlobKey       string `json:"blob_key"`
}

// DocumentMetadataUpdatedPayload is the payload for document.metadata_updated events.
type DocumentMetadataUpdatedPayload struct {
	TenantID   string `json:"tenant_id"`
	DocumentID string `json:"document_id"`
}

// DocumentDeletedPayload is the payload for document.deleted events.
type DocumentDeletedPayload struct {
	TenantID   string `json:"tenant_id"`
	DocumentID string `json:"document_id"`
}

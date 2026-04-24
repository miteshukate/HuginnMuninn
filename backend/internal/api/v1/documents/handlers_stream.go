package documents

import (
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/huginnmuninn/dms/internal/api/responders"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	docdomain "github.com/huginnmuninn/dms/internal/domain/documents"
	domrepo "github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/storage/blob"
)

// StreamHandlers handles document streaming endpoints (download + preview).
type StreamHandlers struct {
	readSvc   *docdomain.ReadService
	blobStore blob.BlobStore
}

// NewStreamHandlers creates StreamHandlers.
func NewStreamHandlers(readSvc *docdomain.ReadService, blobStore blob.BlobStore) *StreamHandlers {
	return &StreamHandlers{readSvc: readSvc, blobStore: blobStore}
}

// Download handles GET /documents/:documentId/versions/:versionId/download
func (h *StreamHandlers) Download(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	docID, err := uuid.Parse(c.Param("documentId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "documentId", Message: "must be a valid UUID"}})
		return
	}
	verID, err := uuid.Parse(c.Param("versionId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "versionId", Message: "must be a valid UUID"}})
		return
	}

	// Authz check on document
	doc, err := h.readSvc.GetByID(c.Request.Context(), p, docID)
	if err != nil {
		handleDocAuthzError(c, err)
		return
	}
	_ = doc

	// Authz: download
	if authzErr := p.HasRole("viewer") || p.HasRole("editor") || p.HasRole("admin"); !authzErr {
		responders.Forbidden(c, "access denied")
		return
	}

	// Fetch version
	versions, _, err := h.readSvc.ListVersions(c.Request.Context(), p, docID, 1, 1000)
	if err != nil {
		responders.InternalError(c, "failed to list versions")
		return
	}
	var blobKey string
	var contentType string
	var filename string
	for _, v := range versions {
		if v.ID == verID {
			blobKey = v.BlobKey
			contentType = v.ContentType
			filename = doc.Filename
			break
		}
	}
	if blobKey == "" {
		responders.NotFound(c, "version not found")
		return
	}

	rc, info, err := h.blobStore.Get(c.Request.Context(), blobKey)
	if err != nil {
		responders.ServiceUnavailable(c, "blob unavailable")
		return
	}
	defer rc.Close()

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, filename))
	c.Header("Content-Type", contentType)
	if info.Size > 0 {
		c.Header("Content-Length", fmt.Sprintf("%d", info.Size))
	}
	c.Status(http.StatusOK)
	io.Copy(c.Writer, rc) //nolint:errcheck
}

// Preview handles GET /documents/:documentId/versions/:versionId/preview
func (h *StreamHandlers) Preview(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	docID, err := uuid.Parse(c.Param("documentId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "documentId", Message: "must be a valid UUID"}})
		return
	}
	verID, err := uuid.Parse(c.Param("versionId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "versionId", Message: "must be a valid UUID"}})
		return
	}

	doc, err := h.readSvc.GetByID(c.Request.Context(), p, docID)
	if err != nil {
		handleDocAuthzError(c, err)
		return
	}
	_ = doc

	versions, _, err := h.readSvc.ListVersions(c.Request.Context(), p, docID, 1, 1000)
	if err != nil {
		responders.InternalError(c, "failed to list versions")
		return
	}
	var blobKey string
	var contentType string
	for _, v := range versions {
		if v.ID == verID {
			blobKey = v.BlobKey
			contentType = v.ContentType
			break
		}
	}
	if blobKey == "" {
		responders.NotFound(c, "version not found")
		return
	}

	// Check preview allowlist BEFORE opening the stream.
	if !docdomain.IsPreviewable(contentType) {
		responders.UnsupportedMediaType(c, "preview not supported for this content type")
		return
	}

	_ = authz.ActionDocumentPreview // ensure import used

	rc, info, err := h.blobStore.Get(c.Request.Context(), blobKey)
	if err != nil {
		responders.ServiceUnavailable(c, "blob unavailable")
		return
	}
	defer rc.Close()

	c.Header("Content-Disposition", "inline")
	c.Header("Content-Type", contentType)
	if info.Size > 0 {
		c.Header("Content-Length", fmt.Sprintf("%d", info.Size))
	}
	c.Status(http.StatusOK)
	io.Copy(c.Writer, rc) //nolint:errcheck
}

// ensure domrepo import is used
var _ = domrepo.ErrNotFound

package documents

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/huginnmuninn/dms/internal/api/responders"
	docdomain "github.com/huginnmuninn/dms/internal/domain/documents"
)

const maxUploadBytes = 500 * 1024 * 1024 // 500MB

// UploadHandlers handles document upload endpoints.
type UploadHandlers struct {
	svc *docdomain.UploadService
}

// NewUploadHandlers creates UploadHandlers.
func NewUploadHandlers(svc *docdomain.UploadService) *UploadHandlers {
	return &UploadHandlers{svc: svc}
}

// CreateDocument handles POST /documents (multipart upload)
func (h *UploadHandlers) CreateDocument(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	correlationID := middleware.GetCorrelationID(c)

	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "body", Message: "must be multipart/form-data"}})
		return
	}

	fh, err := c.FormFile("file")
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "file", Message: "required"}})
		return
	}
	if fh.Size > maxUploadBytes {
		responders.PayloadTooLarge(c, "file exceeds 500MB limit")
		return
	}
	title := c.PostForm("title")
	if title == "" {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "title", Message: "required"}})
		return
	}
	folderIDStr := c.PostForm("folderId")
	if folderIDStr == "" {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "folderId", Message: "required"}})
		return
	}
	folderID, err := uuid.Parse(folderIDStr)
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "folderId", Message: "must be a valid UUID"}})
		return
	}

	f, err := fh.Open()
	if err != nil {
		responders.InternalError(c, "failed to read file")
		return
	}
	defer f.Close()

	params := docdomain.UploadParams{
		FolderID:    folderID,
		Title:       title,
		Filename:    fh.Filename,
		ContentType: fh.Header.Get("Content-Type"),
		Body:        f,
		Size:        fh.Size,
	}
	if params.ContentType == "" {
		params.ContentType = "application/octet-stream"
	}

	doc, _, err := h.svc.Upload(c.Request.Context(), p, correlationID, params)
	if err != nil {
		handleDocAuthzError(c, err)
		return
	}
	dto := docToDTO(doc)
	c.Header("ETag", `"`+dto.Etag+`"`)
	c.JSON(http.StatusCreated, gin.H{"data": dto})
}

package documents

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/huginnmuninn/dms/internal/api/responders"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	docdomain "github.com/huginnmuninn/dms/internal/domain/documents"
	domrepo "github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
)

// DocumentDTO is the API representation of a Document.
type DocumentDTO struct {
	ID          string   `json:"id"`
	TenantID    string   `json:"tenantId"`
	FolderID    string   `json:"folderId"`
	Title       string   `json:"title"`
	Filename    string   `json:"filename"`
	ContentType string   `json:"contentType"`
	SizeBytes   int64    `json:"sizeBytes"`
	Tags        []string `json:"tags"`
	Etag        string   `json:"etag"`
	CreatedAt   string   `json:"createdAt"`
	UpdatedAt   string   `json:"updatedAt"`
}

func docToDTO(d *models.Document) DocumentDTO {
	tags := []string(d.TagList)
	if tags == nil {
		tags = []string{}
	}
	return DocumentDTO{
		ID:          d.ID.String(),
		TenantID:    d.TenantID.String(),
		FolderID:    d.FolderID.String(),
		Title:       d.Title,
		Filename:    d.Filename,
		ContentType: d.ContentType,
		SizeBytes:   d.SizeBytes,
		Tags:        tags,
		Etag:        d.Etag,
		CreatedAt:   d.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   d.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

// ReadHandlers handles document read endpoints.
type ReadHandlers struct {
	svc *docdomain.ReadService
}

// NewReadHandlers creates ReadHandlers.
func NewReadHandlers(svc *docdomain.ReadService) *ReadHandlers {
	return &ReadHandlers{svc: svc}
}

// GetDocument handles GET /documents/:documentId
func (h *ReadHandlers) GetDocument(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	id, err := uuid.Parse(c.Param("documentId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "documentId", Message: "must be a valid UUID"}})
		return
	}
	doc, err := h.svc.GetByID(c.Request.Context(), p, id)
	if err != nil {
		handleDocAuthzError(c, err)
		return
	}
	responders.JSON(c, docToDTO(doc))
}

func handleDocAuthzError(c *gin.Context, err error) {
	var ae *authz.AuthzError
	if errors.As(err, &ae) {
		responders.NotFoundOrForbidden(c, ae.AntiEnumerate, "access denied")
		return
	}
	if errors.Is(err, domrepo.ErrNotFound) {
		responders.NotFound(c, "not found")
		return
	}
	responders.InternalError(c, "internal error")
}

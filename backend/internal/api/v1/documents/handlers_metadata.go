package documents

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/huginnmuninn/dms/internal/api/responders"
	docdomain "github.com/huginnmuninn/dms/internal/domain/documents"
)

// MetadataHandlers handles document metadata endpoints.
type MetadataHandlers struct {
	svc *docdomain.MetadataService
}

// NewMetadataHandlers creates MetadataHandlers.
func NewMetadataHandlers(svc *docdomain.MetadataService) *MetadataHandlers {
	return &MetadataHandlers{svc: svc}
}

type patchDocumentRequest struct {
	Title      *string            `json:"title"`
	Tags       *[]string          `json:"tags"`
	Properties *map[string]string `json:"properties"`
}

// PatchDocument handles PATCH /documents/:documentId
func (h *MetadataHandlers) PatchDocument(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	correlationID := middleware.GetCorrelationID(c)
	id, err := uuid.Parse(c.Param("documentId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "documentId", Message: "must be a valid UUID"}})
		return
	}
	var req patchDocumentRequest
	if !responders.BindJSON(c, &req) {
		return
	}

	ifMatch := c.GetHeader("If-Match")
	// Strip quotes from ETag header if present.
	if len(ifMatch) >= 2 && ifMatch[0] == '"' && ifMatch[len(ifMatch)-1] == '"' {
		ifMatch = ifMatch[1 : len(ifMatch)-1]
	}

	params := docdomain.UpdateParams{
		Title:      req.Title,
		Tags:       req.Tags,
		Properties: req.Properties,
		IfMatch:    ifMatch,
	}
	doc, err := h.svc.Update(c.Request.Context(), p, correlationID, id, params)
	if err != nil {
		if errors.Is(err, docdomain.ErrConflict) {
			responders.Conflict(c, "etag mismatch; resource was modified by another request")
			return
		}
		handleDocAuthzError(c, err)
		return
	}
	dto := docToDTO(doc)
	c.Header("ETag", `"`+dto.Etag+`"`)
	c.JSON(http.StatusOK, gin.H{"data": dto})
}

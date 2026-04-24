package search

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/huginnmuninn/dms/internal/api/responders"
	"github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/search/opensearch"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
)

// Handlers handles search endpoints.
type Handlers struct {
	searchClient *opensearch.Client
	docRepo      repo.DocumentRepository
}

// NewHandlers creates search Handlers.
func NewHandlers(searchClient *opensearch.Client, docRepo repo.DocumentRepository) *Handlers {
	return &Handlers{searchClient: searchClient, docRepo: docRepo}
}

// SearchDocumentDTO is the API representation of a search result.
type SearchDocumentDTO struct {
	ID          string   `json:"id"`
	TenantID    string   `json:"tenantId"`
	FolderID    string   `json:"folderId"`
	Title       string   `json:"title"`
	Filename    string   `json:"filename"`
	ContentType string   `json:"contentType"`
	SizeBytes   int64    `json:"sizeBytes"`
	Tags        []string `json:"tags"`
	Etag        string   `json:"etag"`
	Score       float64  `json:"score"`
	CreatedAt   string   `json:"createdAt"`
	UpdatedAt   string   `json:"updatedAt"`
}

// SearchDocuments handles GET /search/documents
func (h *Handlers) SearchDocuments(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	q := c.Query("q")
	folderIDStr := c.Query("folderId")
	tagsStr := c.Query("tags")
	page := queryIntS(c, "page", 1)
	pageSize := queryIntS(c, "pageSize", 20)
	if pageSize > 100 {
		pageSize = 100
	}

	var folderIDPtr *string
	if folderIDStr != "" {
		folderIDPtr = &folderIDStr
	}
	var tags []string
	if tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
	}

	hits, total, err := h.searchClient.Search(c.Request.Context(), p.TenantID.String(), q, folderIDPtr, tags, page, pageSize)
	if err != nil {
		responders.ServiceUnavailable(c, "search unavailable")
		return
	}

	// Hydrate from Postgres to apply business rules and get fresh data.
	dtos := make([]SearchDocumentDTO, 0, len(hits))
	for _, hit := range hits {
		docID, err := uuid.Parse(hit.DocumentID)
		if err != nil {
			continue
		}
		doc, err := h.docRepo.GetByID(c.Request.Context(), p.TenantID, docID)
		if err != nil {
			continue // Skip stale index entries
		}
		dtos = append(dtos, docToSearchDTO(doc, hit.Score))
	}

	pg := page
	ps := pageSize
	c.JSON(http.StatusOK, gin.H{
		"data": dtos,
		"meta": gin.H{"page": pg, "pageSize": ps, "total": total},
	})
}

func docToSearchDTO(d *models.Document, score float64) SearchDocumentDTO {
	tags := []string(d.TagList)
	if tags == nil {
		tags = []string{}
	}
	return SearchDocumentDTO{
		ID:          d.ID.String(),
		TenantID:    d.TenantID.String(),
		FolderID:    d.FolderID.String(),
		Title:       d.Title,
		Filename:    d.Filename,
		ContentType: d.ContentType,
		SizeBytes:   d.SizeBytes,
		Tags:        tags,
		Etag:        d.Etag,
		Score:       score,
		CreatedAt:   d.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   d.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func queryIntS(c *gin.Context, key string, def int) int {
	s := c.Query(key)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return def
	}
	return n
}

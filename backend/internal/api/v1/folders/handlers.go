package folders

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/huginnmuninn/dms/internal/api/responders"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	"github.com/huginnmuninn/dms/internal/domain/documents"
	"github.com/huginnmuninn/dms/internal/domain/folders"
	domrepo "github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
)

// FolderDTO is the API response for a folder.
type FolderDTO struct {
	ID        string  `json:"id"`
	TenantID  string  `json:"tenantId"`
	ParentID  *string `json:"parentId"`
	Name      string  `json:"name"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

func folderToDTO(f *models.Folder) FolderDTO {
	dto := FolderDTO{
		ID:        f.ID.String(),
		TenantID:  f.TenantID.String(),
		Name:      f.Name,
		CreatedAt: f.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: f.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if f.ParentID != nil {
		s := f.ParentID.String()
		dto.ParentID = &s
	}
	return dto
}

// ChildrenResponse holds folders + paginated documents.
type ChildrenResponse struct {
	Folders   []FolderDTO   `json:"folders"`
	Documents []DocumentDTO `json:"documents"`
}

// DocumentDTO is the API response for a document.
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

// Handlers handles folder read endpoints.
type Handlers struct {
	svc     *folders.Service
	docsSvc *documents.ReadService
}

// NewHandlers creates folder Handlers.
func NewHandlers(svc *folders.Service, docsSvc *documents.ReadService) *Handlers {
	return &Handlers{svc: svc, docsSvc: docsSvc}
}

func handleAuthzError(c *gin.Context, err error) {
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

// GetRoot handles GET /folders/root
func (h *Handlers) GetRoot(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	folder, err := h.svc.GetRoot(c.Request.Context(), p)
	if err != nil {
		handleAuthzError(c, err)
		return
	}
	dto := folderToDTO(folder)
	responders.JSON(c, dto)
}

// GetFolder handles GET /folders/:folderId
func (h *Handlers) GetFolder(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	id, err := uuid.Parse(c.Param("folderId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "folderId", Message: "must be a valid UUID"}})
		return
	}
	folder, err := h.svc.GetByID(c.Request.Context(), p, id)
	if err != nil {
		handleAuthzError(c, err)
		return
	}
	responders.JSON(c, folderToDTO(folder))
}

// GetChildren handles GET /folders/:folderId/children
func (h *Handlers) GetChildren(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	id, err := uuid.Parse(c.Param("folderId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "folderId", Message: "must be a valid UUID"}})
		return
	}

	page := queryInt(c, "page", 1)
	pageSize := queryInt(c, "pageSize", 20)
	if pageSize > 100 {
		pageSize = 100
	}

	childFolders, err := h.svc.ListChildren(c.Request.Context(), p, id)
	if err != nil {
		handleAuthzError(c, err)
		return
	}

	docs, total, err := h.docsSvc.ListByFolder(c.Request.Context(), p, id, page, pageSize)
	if err != nil {
		handleAuthzError(c, err)
		return
	}

	folderDTOs := make([]FolderDTO, 0, len(childFolders))
	for i := range childFolders {
		folderDTOs = append(folderDTOs, folderToDTO(&childFolders[i]))
	}
	docDTOs := make([]DocumentDTO, 0, len(docs))
	for i := range docs {
		docDTOs = append(docDTOs, docToDTO(&docs[i]))
	}

	pg := page
	ps := pageSize
	c.JSON(http.StatusOK, gin.H{
		"data": ChildrenResponse{Folders: folderDTOs, Documents: docDTOs},
		"meta": gin.H{"page": pg, "pageSize": ps, "total": total},
	})
}

func queryInt(c *gin.Context, key string, def int) int {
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

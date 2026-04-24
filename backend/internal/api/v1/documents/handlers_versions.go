package documents

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/huginnmuninn/dms/internal/api/responders"
	docdomain "github.com/huginnmuninn/dms/internal/domain/documents"
	domrepo "github.com/huginnmuninn/dms/internal/domain/repo"
)

// VersionDTO is the API representation of a DocumentVersion.
type VersionDTO struct {
	ID            string `json:"id"`
	DocumentID    string `json:"documentId"`
	VersionNumber int    `json:"versionNumber"`
	ContentType   string `json:"contentType"`
	SizeBytes     int64  `json:"sizeBytes"`
	Checksum      string `json:"checksum"`
	CreatedAt     string `json:"createdAt"`
	CreatedBy     string `json:"createdBy"`
}

// VersionHandlers handles document version endpoints.
type VersionHandlers struct {
	readSvc   *docdomain.ReadService
	uploadSvc *docdomain.UploadService
}

// NewVersionHandlers creates VersionHandlers.
func NewVersionHandlers(readSvc *docdomain.ReadService, uploadSvc *docdomain.UploadService) *VersionHandlers {
	return &VersionHandlers{readSvc: readSvc, uploadSvc: uploadSvc}
}

// ListVersions handles GET /documents/:documentId/versions
func (h *VersionHandlers) ListVersions(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	docID, err := uuid.Parse(c.Param("documentId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "documentId", Message: "must be a valid UUID"}})
		return
	}
	page := queryIntV(c, "page", 1)
	pageSize := queryIntV(c, "pageSize", 20)
	if pageSize > 100 {
		pageSize = 100
	}
	versions, total, err := h.readSvc.ListVersions(c.Request.Context(), p, docID, page, pageSize)
	if err != nil {
		handleDocAuthzError(c, err)
		return
	}
	dtos := make([]VersionDTO, 0, len(versions))
	for i := range versions {
		v := &versions[i]
		dtos = append(dtos, VersionDTO{
			ID:            v.ID.String(),
			DocumentID:    v.DocumentID.String(),
			VersionNumber: v.VersionNumber,
			ContentType:   v.ContentType,
			SizeBytes:     v.SizeBytes,
			Checksum:      v.Checksum,
			CreatedAt:     v.CreatedAt.Format("2006-01-02T15:04:05Z"),
			CreatedBy:     v.CreatedBy,
		})
	}
	pg := page
	ps := pageSize
	c.JSON(http.StatusOK, gin.H{
		"data": dtos,
		"meta": gin.H{"page": pg, "pageSize": ps, "total": total},
	})
}

// AddVersion handles POST /documents/:documentId/versions
func (h *VersionHandlers) AddVersion(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	correlationID := middleware.GetCorrelationID(c)
	docID, err := uuid.Parse(c.Param("documentId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "documentId", Message: "must be a valid UUID"}})
		return
	}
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
	f, err := fh.Open()
	if err != nil {
		responders.InternalError(c, "failed to read file")
		return
	}
	defer f.Close()

	params := docdomain.UploadParams{
		Filename:    fh.Filename,
		ContentType: fh.Header.Get("Content-Type"),
		Body:        f,
		Size:        fh.Size,
	}
	if params.ContentType == "" {
		params.ContentType = "application/octet-stream"
	}

	doc, ver, err := h.uploadSvc.AddVersion(c.Request.Context(), p, correlationID, docID, params)
	if err != nil {
		if errors.Is(err, domrepo.ErrNotFound) {
			responders.NotFound(c, "document not found")
			return
		}
		handleDocAuthzError(c, err)
		return
	}
	_ = doc
	c.JSON(http.StatusCreated, gin.H{"data": VersionDTO{
		ID:            ver.ID.String(),
		DocumentID:    ver.DocumentID.String(),
		VersionNumber: ver.VersionNumber,
		ContentType:   ver.ContentType,
		SizeBytes:     ver.SizeBytes,
		Checksum:      ver.Checksum,
		CreatedAt:     ver.CreatedAt.Format("2006-01-02T15:04:05Z"),
		CreatedBy:     ver.CreatedBy,
	}})
}

func queryIntV(c *gin.Context, key string, def int) int {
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

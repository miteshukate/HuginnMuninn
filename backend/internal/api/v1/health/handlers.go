package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/huginnmuninn/dms/internal/storage/blob"
	"gorm.io/gorm"
)

// SearchHealthChecker can check OpenSearch health.
type SearchHealthChecker interface {
	Health(ctx context.Context) error
}

// Handlers handles health endpoints.
type Handlers struct {
	db        *gorm.DB
	blobStore blob.BlobStore
	search    SearchHealthChecker
}

// NewHandlers creates health Handlers.
func NewHandlers(db *gorm.DB, blobStore blob.BlobStore, search SearchHealthChecker) *Handlers {
	return &Handlers{db: db, blobStore: blobStore, search: search}
}

type dependencyStatus struct {
	Status  string `json:"status"`
	Latency string `json:"latency,omitempty"`
	Error   string `json:"error,omitempty"`
}

type healthResponse struct {
	Status       string                      `json:"status"`
	Dependencies map[string]dependencyStatus `json:"dependencies"`
}

// GetHealth handles GET /health
func (h *Handlers) GetHealth(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	deps := make(map[string]dependencyStatus)
	overallOK := true

	// Postgres
	start := time.Now()
	dbStatus := dependencyStatus{Status: "ok", Latency: ""}
	if sqlDB, err := h.db.DB(); err != nil || sqlDB.PingContext(ctx) != nil {
		dbStatus.Status = "error"
		if err != nil {
			dbStatus.Error = err.Error()
		}
		overallOK = false
	}
	dbStatus.Latency = time.Since(start).String()
	deps["postgres"] = dbStatus

	// Blob
	start = time.Now()
	blobStatus := dependencyStatus{Status: "ok"}
	if err := h.blobStore.Health(ctx); err != nil {
		blobStatus.Status = "error"
		blobStatus.Error = err.Error()
		overallOK = false
	}
	blobStatus.Latency = time.Since(start).String()
	deps["blob"] = blobStatus

	// OpenSearch
	start = time.Now()
	searchStatus := dependencyStatus{Status: "ok"}
	if h.search != nil {
		if err := h.search.Health(ctx); err != nil {
			searchStatus.Status = "error"
			searchStatus.Error = err.Error()
			overallOK = false
		}
	} else {
		searchStatus.Status = "disabled"
	}
	searchStatus.Latency = time.Since(start).String()
	deps["opensearch"] = searchStatus

	status := "ok"
	httpStatus := http.StatusOK
	if !overallOK {
		status = "degraded"
		httpStatus = http.StatusServiceUnavailable
	}

	c.JSON(httpStatus, gin.H{"data": healthResponse{Status: status, Dependencies: deps}})
}

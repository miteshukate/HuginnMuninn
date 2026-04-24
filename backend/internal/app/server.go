package app

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/huginnmuninn/dms/internal/api/v1/auth"
	apidocs "github.com/huginnmuninn/dms/internal/api/v1/documents"
	apifolders "github.com/huginnmuninn/dms/internal/api/v1/folders"
	apihealth "github.com/huginnmuninn/dms/internal/api/v1/health"
	apisearch "github.com/huginnmuninn/dms/internal/api/v1/search"
	"github.com/huginnmuninn/dms/internal/config"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	"github.com/huginnmuninn/dms/internal/domain/documents"
	"github.com/huginnmuninn/dms/internal/domain/folders"
	"github.com/huginnmuninn/dms/internal/observability"
	"github.com/huginnmuninn/dms/internal/search/opensearch"
	"github.com/huginnmuninn/dms/internal/security/authn"
	"github.com/huginnmuninn/dms/internal/storage/blob"
	"github.com/huginnmuninn/dms/internal/storage/postgres/repo"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// Server holds the HTTP server and its dependencies.
type Server struct {
	httpServer *http.Server
	cfg        *config.Config
}

// NewServer wires up all dependencies and creates the HTTP server.
func NewServer(
	cfg *config.Config,
	db *gorm.DB,
	blobStore blob.BlobStore,
	osClient *opensearch.Client,
) *Server {
	observability.InitLogger(cfg.LogLevel)

	// Repos
	folderRepo := repo.NewFolderRepository(db)
	docRepo := repo.NewDocumentRepository(db)
	verRepo := repo.NewVersionRepository(db)
	propRepo := repo.NewPropertyRepository(db)
	outboxRepo := repo.NewOutboxRepository(db)

	// Authz
	policy := authz.NewDefaultPolicy(true)

	// Domain services
	folderSvc := folders.New(folderRepo, policy)
	folderMutSvc := folders.NewMutationService(folderRepo, policy)
	docReadSvc := documents.NewReadService(docRepo, propRepo, verRepo, policy)
	docUploadSvc := documents.NewUploadService(docRepo, verRepo, outboxRepo, blobStore, policy)
	docMetaSvc := documents.NewMetadataService(docRepo, propRepo, outboxRepo, policy)

	// Auth verifier
	// devHMACSecret must be the same value used by DevSessionHandlers to sign tokens.
	const devHMACSecret = "dev-secret-change-me"
	var verifier authn.Verifier
	if cfg.DevAuthMode {
		log.Warn().Msg("DEV AUTH MODE ENABLED — never use in production")
		// Use JWTVerifier so tokens issued by CreateSession can be verified.
		// Issuer and Audience are intentionally empty in dev mode.
		verifier = authn.NewJWTVerifier("", "", []byte(devHMACSecret))
	} else {
		verifier = authn.NewJWTVerifier(cfg.Auth.JWTIssuer, cfg.Auth.JWTAudience, []byte(cfg.Auth.JWKSUrl))
	}

	// Gin engine
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(cfg.CORS)) // must be first so preflight OPTIONS is handled before auth
	r.Use(middleware.CorrelationID())
	r.Use(observability.RequestLogger())

	// Health (unauthenticated)
	healthH := apihealth.NewHandlers(db, blobStore, osClient)
	r.GET("/api/v1/health", healthH.GetHealth)

	// Auth (dev mode only)
	if cfg.DevAuthMode {
		devAuth := auth.NewDevSessionHandlers([]byte(devHMACSecret))
		r.POST("/api/v1/auth/session", devAuth.CreateSession)
		r.DELETE("/api/v1/auth/session", devAuth.DeleteSession)
	}

	// Authenticated routes
	api := r.Group("/api/v1", middleware.AuthN(verifier))

	// Folders
	foldersH := apifolders.NewHandlers(folderSvc, docReadSvc)
	foldMutH := apifolders.NewMutationHandlers(folderMutSvc)
	api.GET("/folders/root", foldersH.GetRoot)
	api.GET("/folders/:folderId", foldersH.GetFolder)
	api.GET("/folders/:folderId/children", foldersH.GetChildren)
	api.POST("/folders", foldMutH.CreateFolder)
	api.PATCH("/folders/:folderId", foldMutH.PatchFolder)
	api.POST("/folders/:folderId/move", foldMutH.MoveFolder)
	api.DELETE("/folders/:folderId", foldMutH.DeleteFolder)

	// Documents
	readH := apidocs.NewReadHandlers(docReadSvc)
	uploadH := apidocs.NewUploadHandlers(docUploadSvc)
	metaH := apidocs.NewMetadataHandlers(docMetaSvc)
	streamH := apidocs.NewStreamHandlers(docReadSvc, blobStore)
	verH := apidocs.NewVersionHandlers(docReadSvc, docUploadSvc)

	api.POST("/documents", uploadH.CreateDocument)
	api.GET("/documents/:documentId", readH.GetDocument)
	api.PATCH("/documents/:documentId", metaH.PatchDocument)
	api.GET("/documents/:documentId/versions", verH.ListVersions)
	api.POST("/documents/:documentId/versions", verH.AddVersion)
	api.GET("/documents/:documentId/versions/:versionId/download", streamH.Download)
	api.GET("/documents/:documentId/versions/:versionId/preview", streamH.Preview)

	// Search
	if osClient != nil {
		searchH := apisearch.NewHandlers(osClient, docRepo)
		api.GET("/search/documents", searchH.SearchDocuments)
	}

	srv := &http.Server{
		Addr:         cfg.HTTP.Addr,
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.HTTP.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.HTTP.WriteTimeout) * time.Second,
	}
	return &Server{httpServer: srv, cfg: cfg}
}

// Run starts the HTTP server.
func (s *Server) Run() error {
	log.Info().Str("addr", s.cfg.HTTP.Addr).Msg("starting server")
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

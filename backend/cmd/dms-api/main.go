package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/huginnmuninn/dms/internal/app"
	"github.com/huginnmuninn/dms/internal/config"
	"github.com/huginnmuninn/dms/internal/search/opensearch"
	"github.com/huginnmuninn/dms/internal/storage/blob"
	blobdisk "github.com/huginnmuninn/dms/internal/storage/blob/disk"
	blobminio "github.com/huginnmuninn/dms/internal/storage/blob/minio"
	pgstore "github.com/huginnmuninn/dms/internal/storage/postgres"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	// Postgres
	db, err := pgstore.Open(cfg.DB.DSN)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to postgres")
	}

	// Blob store
	var blobStore blob.BlobStore
	switch cfg.Blob.Backend {
	case "disk":
		blobStore, err = blobdisk.New(cfg.Blob.DiskRoot)
		if err != nil {
			log.Fatal().Err(err).Msg("failed to init disk blob store")
		}
	case "minio":
		blobStore, err = blobminio.New(
			cfg.Blob.Minio.Endpoint,
			cfg.Blob.Minio.AccessKey,
			cfg.Blob.Minio.SecretKey,
			cfg.Blob.Minio.Bucket,
			cfg.Blob.Minio.UseSSL,
		)
		if err != nil {
			log.Fatal().Err(err).Msg("failed to init minio blob store")
		}
	}

	// OpenSearch (optional)
	var osClient *opensearch.Client
	if cfg.OpenSearch.Endpoint != "" {
		osClient, err = opensearch.New(
			cfg.OpenSearch.Endpoint,
			cfg.OpenSearch.Username,
			cfg.OpenSearch.Password,
			cfg.OpenSearch.Index,
		)
		if err != nil {
			log.Warn().Err(err).Msg("failed to init opensearch client; search will be unavailable")
			osClient = nil
		}
	}

	server := app.NewServer(cfg, db, blobStore, osClient)

	// Start server
	go func() {
		if err := server.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.HTTP.ShutdownTimeout)*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("server shutdown error")
	}
	log.Info().Msg("server stopped")
}

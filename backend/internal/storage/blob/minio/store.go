package miniostore

import (
	"context"
	"fmt"
	"io"

	"github.com/huginnmuninn/dms/internal/storage/blob"
	miniogo "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Store is a MinIO-backed BlobStore.
type Store struct {
	client *miniogo.Client
	bucket string
}

var _ blob.BlobStore = (*Store)(nil)

// New creates a MinIO Store.
func New(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*Store, error) {
	client, err := miniogo.New(endpoint, &miniogo.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio new client: %w", err)
	}
	return &Store{client: client, bucket: bucket}, nil
}

// EnsureBucket creates the bucket if it doesn't exist.
func (s *Store) EnsureBucket(ctx context.Context, region string) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return fmt.Errorf("minio bucket exists: %w", err)
	}
	if !exists {
		if err := s.client.MakeBucket(ctx, s.bucket, miniogo.MakeBucketOptions{Region: region}); err != nil {
			return fmt.Errorf("minio make bucket: %w", err)
		}
	}
	return nil
}

// Put stores a blob in MinIO.
func (s *Store) Put(ctx context.Context, key string, r io.Reader, opts blob.PutOptions) (blob.BlobInfo, error) {
	info, err := s.client.PutObject(ctx, s.bucket, key, r, opts.Size, miniogo.PutObjectOptions{
		ContentType: opts.ContentType,
	})
	if err != nil {
		return blob.BlobInfo{}, fmt.Errorf("minio put: %w", err)
	}
	return blob.BlobInfo{
		Key:         key,
		Size:        info.Size,
		ContentType: opts.ContentType,
		ETag:        info.ETag,
		Checksum:    info.ETag,
	}, nil
}

// Get retrieves a blob from MinIO.
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, blob.BlobInfo, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, key, miniogo.GetObjectOptions{})
	if err != nil {
		return nil, blob.BlobInfo{}, fmt.Errorf("minio get: %w", err)
	}
	stat, err := obj.Stat()
	if err != nil {
		obj.Close()
		return nil, blob.BlobInfo{}, fmt.Errorf("minio stat: %w", err)
	}
	return obj, blob.BlobInfo{
		Key:         key,
		Size:        stat.Size,
		ContentType: stat.ContentType,
		ETag:        stat.ETag,
	}, nil
}

// Delete removes a blob from MinIO.
func (s *Store) Delete(ctx context.Context, key string) error {
	return s.client.RemoveObject(ctx, s.bucket, key, miniogo.RemoveObjectOptions{})
}

// Health checks MinIO connectivity.
func (s *Store) Health(ctx context.Context) error {
	_, err := s.client.BucketExists(ctx, s.bucket)
	return err
}

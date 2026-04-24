package disk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/huginnmuninn/dms/internal/storage/blob"
)

// Store is a disk-backed BlobStore.
type Store struct {
	root string
}

var _ blob.BlobStore = (*Store)(nil)

// New creates a disk Store rooted at root. The directory is created if missing.
func New(root string) (*Store, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("disk store: mkdir %s: %w", root, err)
	}
	return &Store{root: root}, nil
}

func (s *Store) path(key string) string {
	return filepath.Join(s.root, filepath.FromSlash(key))
}

// Put writes the data to disk atomically (temp file + rename) and computes SHA-256.
func (s *Store) Put(ctx context.Context, key string, r io.Reader, opts blob.PutOptions) (blob.BlobInfo, error) {
	dest := s.path(key)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return blob.BlobInfo{}, fmt.Errorf("disk put mkdir: %w", err)
	}

	// Write to a temp file in the same directory for atomic rename.
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".tmp-")
	if err != nil {
		return blob.BlobInfo{}, fmt.Errorf("disk put tempfile: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		tmp.Close()
		os.Remove(tmpName) // no-op if already renamed
	}()

	h := sha256.New()
	mw := io.MultiWriter(tmp, h)
	written, err := io.Copy(mw, r)
	if err != nil {
		return blob.BlobInfo{}, fmt.Errorf("disk put write: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return blob.BlobInfo{}, fmt.Errorf("disk put fsync: %w", err)
	}
	tmp.Close()

	if err := os.Rename(tmpName, dest); err != nil {
		return blob.BlobInfo{}, fmt.Errorf("disk put rename: %w", err)
	}

	checksum := hex.EncodeToString(h.Sum(nil))
	return blob.BlobInfo{
		Key:         key,
		Size:        written,
		ContentType: opts.ContentType,
		Checksum:    checksum,
		ETag:        checksum[:16],
	}, nil
}

// Get opens a blob for reading.
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, blob.BlobInfo, error) {
	dest := s.path(key)
	f, err := os.Open(dest)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, blob.BlobInfo{}, fmt.Errorf("blob not found: %s", key)
		}
		return nil, blob.BlobInfo{}, fmt.Errorf("disk get: %w", err)
	}
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, blob.BlobInfo{}, fmt.Errorf("disk get stat: %w", err)
	}
	return f, blob.BlobInfo{Key: key, Size: fi.Size()}, nil
}

// Delete removes a blob.
func (s *Store) Delete(ctx context.Context, key string) error {
	dest := s.path(key)
	if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("disk delete: %w", err)
	}
	return nil
}

// Health checks that the root directory is accessible.
func (s *Store) Health(ctx context.Context) error {
	_, err := os.Stat(s.root)
	return err
}

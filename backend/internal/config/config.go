package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	HTTP        HTTPConfig
	DB          DBConfig
	Blob        BlobConfig
	OpenSearch  OpenSearchConfig
	Auth        AuthConfig
	CORS        CORSConfig
	LogLevel    string
	DevAuthMode bool
}

type CORSConfig struct {
	// AllowedOrigin is the value returned in Access-Control-Allow-Origin.
	// Use "*" for development; set an explicit origin in production.
	AllowedOrigin string
}

type HTTPConfig struct {
	Addr            string
	ReadTimeout     int
	WriteTimeout    int
	ShutdownTimeout int
}

type DBConfig struct {
	DSN string
}

type BlobConfig struct {
	Backend  string // "disk" or "minio"
	DiskRoot string
	Minio    MinioConfig
}

type MinioConfig struct {
	Endpoint  string
	Bucket    string
	AccessKey string
	SecretKey string
	UseSSL    bool
}

type OpenSearchConfig struct {
	Endpoint string
	Username string
	Password string
	Index    string
}

type AuthConfig struct {
	JWTIssuer   string
	JWTAudience string
	JWKSUrl     string
}

// Load reads config from environment variables with DMS_ prefix.
// It also loads a ".env" file from the current working directory when present,
// so local development works without manually exporting variables.
// Variables already set in the environment take precedence over the file.
func Load() (*Config, error) {
	_ = loadDotEnv(".env") // best-effort; ignored if file is absent
	cfg := &Config{
		HTTP: HTTPConfig{
			Addr:            getEnv("DMS_HTTP_ADDR", ":8080"),
			ReadTimeout:     getEnvInt("DMS_HTTP_READ_TIMEOUT", 30),
			WriteTimeout:    getEnvInt("DMS_HTTP_WRITE_TIMEOUT", 120),
			ShutdownTimeout: getEnvInt("DMS_HTTP_SHUTDOWN_TIMEOUT", 15),
		},
		DB: DBConfig{
			DSN: getEnv("DMS_DB_DSN", ""),
		},
		Blob: BlobConfig{
			Backend:  getEnv("DMS_BLOB_BACKEND", "disk"),
			DiskRoot: getEnv("DMS_BLOB_DISK_ROOT", "./var/blobs"),
			Minio: MinioConfig{
				Endpoint:  getEnv("DMS_MINIO_ENDPOINT", ""),
				Bucket:    getEnv("DMS_MINIO_BUCKET", "dms"),
				AccessKey: getEnv("DMS_MINIO_ACCESS_KEY", ""),
				SecretKey: getEnv("DMS_MINIO_SECRET_KEY", ""),
				UseSSL:    getEnvBool("DMS_MINIO_USE_SSL", false),
			},
		},
		OpenSearch: OpenSearchConfig{
			Endpoint: getEnv("DMS_OPENSEARCH_ENDPOINT", "http://localhost:9200"),
			Username: getEnv("DMS_OPENSEARCH_USERNAME", ""),
			Password: getEnv("DMS_OPENSEARCH_PASSWORD", ""),
			Index:    getEnv("DMS_OPENSEARCH_INDEX", "dms-documents-v1"),
		},
		Auth: AuthConfig{
			JWTIssuer:   getEnv("DMS_AUTH_JWT_ISSUER", ""),
			JWTAudience: getEnv("DMS_AUTH_JWT_AUDIENCE", ""),
			JWKSUrl:     getEnv("DMS_AUTH_JWKS_URL", ""),
		},
		LogLevel:    getEnv("DMS_LOG_LEVEL", "info"),
		DevAuthMode: getEnvBool("DMS_DEV_AUTH_MODE", false),
		CORS: CORSConfig{
			AllowedOrigin: getEnv("DMS_CORS_ALLOWED_ORIGIN", "http://localhost:5173"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation: %w", err)
	}
	return cfg, nil
}

// Validate checks that required fields are present.
func (c *Config) Validate() error {
	if c.DB.DSN == "" {
		return fmt.Errorf("DMS_DB_DSN is required")
	}
	if c.Blob.Backend != "disk" && c.Blob.Backend != "minio" {
		return fmt.Errorf("DMS_BLOB_BACKEND must be 'disk' or 'minio', got %q", c.Blob.Backend)
	}
	if c.Blob.Backend == "minio" && c.Blob.Minio.Endpoint == "" {
		return fmt.Errorf("DMS_MINIO_ENDPOINT is required when DMS_BLOB_BACKEND=minio")
	}
	return nil
}

// loadDotEnv reads key=value pairs from the given file and sets them as
// environment variables, skipping any key that is already set in the
// environment.  Lines starting with # and blank lines are ignored.
func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err // file simply absent in production — that's fine
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		// Never override a variable that is already in the environment.
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
	return scanner.Err()
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

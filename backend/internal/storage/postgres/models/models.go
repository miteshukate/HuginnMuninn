package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Folder maps to the folders table.
type Folder struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	TenantID  uuid.UUID  `gorm:"type:uuid;not null;index"`
	ParentID  *uuid.UUID `gorm:"type:uuid"`
	Name      string     `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Document maps to the documents table.
type Document struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey"`
	TenantID    uuid.UUID      `gorm:"type:uuid;not null;index"`
	FolderID    uuid.UUID      `gorm:"type:uuid;not null;index"`
	Title       string         `gorm:"not null"`
	Filename    string         `gorm:"not null"`
	ContentType string         `gorm:"not null"`
	SizeBytes   int64          `gorm:"not null"`
	TagList     pq.StringArray `gorm:"type:text[]"`
	Etag        string         `gorm:"not null"`
	DeletedAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// DocumentVersion maps to the document_versions table.
type DocumentVersion struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null"`
	DocumentID    uuid.UUID `gorm:"type:uuid;not null;index"`
	VersionNumber int       `gorm:"not null"`
	BlobKey       string    `gorm:"not null"`
	ContentType   string    `gorm:"not null"`
	SizeBytes     int64     `gorm:"not null"`
	Checksum      string    `gorm:"not null"`
	CreatedAt     time.Time
	CreatedBy     string `gorm:"not null"`
}

// DocumentProperty maps to the document_properties table.
type DocumentProperty struct {
	TenantID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	DocumentID uuid.UUID `gorm:"type:uuid;primaryKey"`
	Key        string    `gorm:"primaryKey"`
	Value      string    `gorm:"not null"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// AuditEvent maps to the audit_events table.
type AuditEvent struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	TenantID        uuid.UUID `gorm:"type:uuid;not null;index"`
	Timestamp       time.Time `gorm:"index"`
	ActorID         string    `gorm:"not null"`
	ActorType       string    `gorm:"not null"`
	Action          string    `gorm:"not null"`
	TargetType      string    `gorm:"not null"`
	TargetID        string    `gorm:"not null"`
	TargetVersionID string
	Outcome         string `gorm:"not null"`
	CorrelationID   string `gorm:"not null"`
	IPAddress       string
	UserAgent       string
	AttributesJSON  []byte `gorm:"type:jsonb"`
}

func (AuditEvent) TableName() string { return "audit_events" }

// DomainEvent maps to the domain_events (outbox) table.
type DomainEvent struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null"`
	EventType     string    `gorm:"not null"`
	OccurredAt    time.Time `gorm:"not null"`
	CorrelationID string    `gorm:"not null"`
	PayloadJSON   []byte    `gorm:"type:jsonb"`
	PublishedAt   *time.Time
	FailedAt      *time.Time
	FailReason    string
	RetryCount    int `gorm:"not null;default:0"`
}

func (DomainEvent) TableName() string { return "domain_events" }

package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	"github.com/huginnmuninn/dms/internal/domain/repo"
	"github.com/huginnmuninn/dms/internal/storage/postgres/models"
	"github.com/rs/zerolog/log"
)

// Outcomes
const (
	OutcomeSuccess = "success"
	OutcomeDenied  = "denied"
	OutcomeError   = "error"
)

// Service emits audit events for sensitive operations.
type Service struct {
	repo repo.AuditRepository
}

// New creates an audit Service.
func New(r repo.AuditRepository) *Service {
	return &Service{repo: r}
}

// EmitParams holds parameters for emitting an audit event.
type EmitParams struct {
	Principal     *authz.Principal
	Action        string
	TargetType    string
	TargetID      string
	TargetVersion string
	Outcome       string
	CorrelationID string
	IPAddress     string
	UserAgent     string
	Attributes    map[string]interface{}
}

// Emit records an audit event. Errors are logged but not returned (audit is best-effort).
func (s *Service) Emit(ctx context.Context, p EmitParams) {
	var actorID string
	var actorType string
	var tenantID uuid.UUID
	if p.Principal != nil {
		actorID = p.Principal.ID
		actorType = string(p.Principal.ActorType)
		tenantID = p.Principal.TenantID
	}

	attrs := []byte("{}")
	if p.Attributes != nil {
		if b, err := json.Marshal(p.Attributes); err == nil {
			attrs = b
		}
	}

	event := &models.AuditEvent{
		ID:              uuid.New(),
		TenantID:        tenantID,
		Timestamp:       time.Now(),
		ActorID:         actorID,
		ActorType:       actorType,
		Action:          p.Action,
		TargetType:      p.TargetType,
		TargetID:        p.TargetID,
		TargetVersionID: p.TargetVersion,
		Outcome:         p.Outcome,
		CorrelationID:   p.CorrelationID,
		IPAddress:       p.IPAddress,
		UserAgent:       p.UserAgent,
		AttributesJSON:  attrs,
	}
	if err := s.repo.Create(ctx, event); err != nil {
		log.Error().Err(err).Str("action", p.Action).Msg("failed to emit audit event")
	}
}

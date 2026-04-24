package authz

import (
	"context"

	"github.com/google/uuid"
)

// ActorType describes the kind of principal making a request.
type ActorType string

const (
	ActorTypeUser    ActorType = "user"
	ActorTypeService ActorType = "service"
)

// Principal represents an authenticated actor.
type Principal struct {
	ID        string
	TenantID  uuid.UUID
	Email     string
	Roles     []string
	ActorType ActorType
}

// HasRole returns true if the principal has the given role.
func (p *Principal) HasRole(role string) bool {
	for _, r := range p.Roles {
		if r == role {
			return true
		}
	}
	return false
}

type contextKey string

const principalKey contextKey = "principal"

// WithPrincipal stores the principal in a context.
func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalKey, p)
}

// PrincipalFromContext retrieves the principal from a context.
// Returns nil if not present.
func PrincipalFromContext(ctx context.Context) *Principal {
	p, _ := ctx.Value(principalKey).(*Principal)
	return p
}

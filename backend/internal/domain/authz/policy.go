package authz

import (
	"context"
	"fmt"
)

// DefaultPolicy is a simple RBAC policy.
// Roles: "admin", "editor", "viewer"
type DefaultPolicy struct {
	// AntiEnumerateForbidden controls whether forbidden reads appear as NOT_FOUND.
	AntiEnumerateForbidden bool
}

var _ Authorizer = (*DefaultPolicy)(nil)

func NewDefaultPolicy(antiEnumerate bool) *DefaultPolicy {
	return &DefaultPolicy{AntiEnumerateForbidden: antiEnumerate}
}

// Authorize implements Authorizer using role-based rules.
func (p *DefaultPolicy) Authorize(ctx context.Context, principal *Principal, action Action, resource Resource) error {
	if principal == nil {
		return &AuthzError{Action: action, Resource: resource, Reason: "no principal", AntiEnumerate: false}
	}
	// Tenant isolation: reject cross-tenant access immediately.
	if resource.TenantID != "" && resource.TenantID != principal.TenantID.String() {
		return &AuthzError{
			Principal:     principal,
			Action:        action,
			Resource:      resource,
			Reason:        "cross-tenant access denied",
			AntiEnumerate: p.AntiEnumerateForbidden,
		}
	}

	allowed := false
	switch action {
	case ActionFolderRead, ActionDocumentRead, ActionDocumentDownload, ActionDocumentPreview:
		allowed = principal.HasRole("admin") || principal.HasRole("editor") || principal.HasRole("viewer")
	case ActionFolderCreate, ActionFolderUpdate, ActionFolderMove, ActionFolderDelete,
		ActionDocumentCreate, ActionDocumentUpdate, ActionDocumentDelete:
		allowed = principal.HasRole("admin") || principal.HasRole("editor")
	case ActionAuditRead:
		allowed = principal.HasRole("admin")
	default:
		allowed = false
	}

	if !allowed {
		return &AuthzError{
			Principal:     principal,
			Action:        action,
			Resource:      resource,
			Reason:        fmt.Sprintf("role %v not permitted for %s", principal.Roles, action),
			AntiEnumerate: p.AntiEnumerateForbidden,
		}
	}
	return nil
}

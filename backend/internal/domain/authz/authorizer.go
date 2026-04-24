package authz

import "context"

// Action describes an operation a principal wants to perform.
type Action string

const (
	ActionFolderRead   Action = "folder:read"
	ActionFolderCreate Action = "folder:create"
	ActionFolderUpdate Action = "folder:update"
	ActionFolderDelete Action = "folder:delete"
	ActionFolderMove   Action = "folder:move"

	ActionDocumentRead     Action = "document:read"
	ActionDocumentCreate   Action = "document:create"
	ActionDocumentUpdate   Action = "document:update"
	ActionDocumentDelete   Action = "document:delete"
	ActionDocumentDownload Action = "document:download"
	ActionDocumentPreview  Action = "document:preview"

	ActionAuditRead Action = "audit:read"
)

// ResourceType describes what the action targets.
type ResourceType string

const (
	ResourceFolder   ResourceType = "folder"
	ResourceDocument ResourceType = "document"
	ResourceAudit    ResourceType = "audit"
)

// Resource describes the target of an action.
type Resource struct {
	Type     ResourceType
	TenantID string
	ID       string
}

// Authorizer decides whether a principal may perform an action on a resource.
type Authorizer interface {
	Authorize(ctx context.Context, principal *Principal, action Action, resource Resource) error
}

// AuthzError is returned when authorization is denied.
type AuthzError struct {
	Principal *Principal
	Action    Action
	Resource  Resource
	Reason    string
	// AntiEnumerate: if true, the caller should return NOT_FOUND instead of FORBIDDEN.
	AntiEnumerate bool
}

func (e *AuthzError) Error() string {
	return "access denied: " + e.Reason
}

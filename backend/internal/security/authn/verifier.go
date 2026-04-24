package authn

import (
	"context"
	"errors"

	"github.com/huginnmuninn/dms/internal/domain/authz"
)

// Verifier validates a raw bearer token and returns a principal.
type Verifier interface {
	Verify(ctx context.Context, token string) (*authz.Principal, error)
}

// ErrInvalidToken is returned when a token cannot be verified.
var ErrInvalidToken = errors.New("invalid or expired token")

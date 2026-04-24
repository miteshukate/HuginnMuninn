package authn

import (
	"context"
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/domain/authz"
)

// JWTVerifier validates JWTs using a JWKS endpoint or static secret.
type JWTVerifier struct {
	Issuer   string
	Audience string
	// For MVP: static HMAC secret. Production should use JWKS.
	Secret []byte
}

var _ Verifier = (*JWTVerifier)(nil)

func NewJWTVerifier(issuer, audience string, secret []byte) *JWTVerifier {
	return &JWTVerifier{Issuer: issuer, Audience: audience, Secret: secret}
}

func (v *JWTVerifier) Verify(ctx context.Context, token string) (*authz.Principal, error) {
	// Build parse options; only validate iss/aud when they are configured.
	opts := []jwt.ParserOption{}
	if v.Issuer != "" {
		opts = append(opts, jwt.WithIssuer(v.Issuer))
	}
	if v.Audience != "" {
		opts = append(opts, jwt.WithAudience(v.Audience))
	}

	parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return v.Secret, nil
	}, opts...)
	if err != nil || !parsed.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	sub, _ := claims["sub"].(string)
	tenantIDStr, _ := claims["tenant_id"].(string)
	email, _ := claims["email"].(string)

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenant_id claim", ErrInvalidToken)
	}

	var roles []string
	if r, ok := claims["roles"].([]interface{}); ok {
		for _, role := range r {
			if s, ok := role.(string); ok {
				roles = append(roles, s)
			}
		}
	}

	return &authz.Principal{
		ID:        sub,
		TenantID:  tenantID,
		Email:     email,
		Roles:     roles,
		ActorType: authz.ActorTypeUser,
	}, nil
}

// DevVerifier accepts a simple "dev-<tenantId>-<userId>-<roles>" token format.
// Only enabled in dev mode.
type DevVerifier struct{}

var _ Verifier = (*DevVerifier)(nil)

func (v *DevVerifier) Verify(ctx context.Context, token string) (*authz.Principal, error) {
	// Format: dev:<tenantId>:<userId>:<role1,role2>
	parts := strings.SplitN(token, ":", 4)
	if len(parts) != 4 || parts[0] != "dev" {
		return nil, ErrInvalidToken
	}
	tenantID, err := uuid.Parse(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	roles := strings.Split(parts[3], ",")
	return &authz.Principal{
		ID:        parts[2],
		TenantID:  tenantID,
		Email:     parts[2] + "@dev.local",
		Roles:     roles,
		ActorType: authz.ActorTypeUser,
	}, nil
}

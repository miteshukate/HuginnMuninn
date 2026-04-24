package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/huginnmuninn/dms/internal/api/responders"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	"github.com/huginnmuninn/dms/internal/security/authn"
)

const principalKey = "principal"

// AuthN returns a middleware that validates Bearer tokens.
func AuthN(verifier authn.Verifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			responders.Unauthorized(c, "authentication required")
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")

		principal, err := verifier.Verify(c.Request.Context(), token)
		if err != nil {
			responders.Unauthorized(c, "invalid or expired token")
			return
		}

		c.Set(principalKey, principal)
		c.Next()
	}
}

// GetPrincipal retrieves the authenticated principal from the Gin context.
func GetPrincipal(c *gin.Context) *authz.Principal {
	v, _ := c.Get(principalKey)
	p, _ := v.(*authz.Principal)
	return p
}

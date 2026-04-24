package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/api/responders"
)

// DevSessionRequest is the request body for creating a dev session.
type DevSessionRequest struct {
	TenantID string   `json:"tenantId" binding:"required"`
	UserID   string   `json:"userId"   binding:"required"`
	Roles    []string `json:"roles"`
}

// DevSessionResponse is the response body for a created dev session.
type DevSessionResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// DevSessionHandlers provides auth endpoints for dev/demo mode only.
type DevSessionHandlers struct {
	hmacSecret []byte
}

// NewDevSessionHandlers creates DevSessionHandlers.
func NewDevSessionHandlers(hmacSecret []byte) *DevSessionHandlers {
	return &DevSessionHandlers{hmacSecret: hmacSecret}
}

// CreateSession creates a short-lived JWT for dev use.
func (h *DevSessionHandlers) CreateSession(c *gin.Context) {
	var req DevSessionRequest
	if !responders.BindJSON(c, &req) {
		return
	}
	if _, err := uuid.Parse(req.TenantID); err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "tenantId", Message: "must be a valid UUID"}})
		return
	}
	if len(req.Roles) == 0 {
		req.Roles = []string{"editor"}
	}

	expiresAt := time.Now().Add(24 * time.Hour)
	claims := jwt.MapClaims{
		"sub":       req.UserID,
		"tenant_id": req.TenantID,
		"roles":     req.Roles,
		"email":     req.UserID + "@dev.local",
		"exp":       expiresAt.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(h.hmacSecret)
	if err != nil {
		responders.InternalError(c, "failed to sign token")
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": DevSessionResponse{Token: signed, ExpiresAt: expiresAt}})
}

// DeleteSession is a no-op for stateless JWTs (client should discard token).
func (h *DevSessionHandlers) DeleteSession(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

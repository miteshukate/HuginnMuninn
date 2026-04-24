package responders

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorCode constants.
const (
	CodeAuthRequired         = "AUTH_REQUIRED"
	CodeForbidden            = "FORBIDDEN"
	CodeNotFound             = "NOT_FOUND"
	CodeValidationError      = "VALIDATION_ERROR"
	CodeConflict             = "CONFLICT"
	CodePayloadTooLarge      = "PAYLOAD_TOO_LARGE"
	CodeUnsupportedMediaType = "UNSUPPORTED_MEDIA_TYPE"
	CodeBackendUnavailable   = "BACKEND_UNAVAILABLE"
	CodeInternalError        = "INTERNAL_ERROR"
)

type errorBody struct {
	Code          string      `json:"code"`
	Message       string      `json:"message"`
	Details       interface{} `json:"details,omitempty"`
	CorrelationID string      `json:"correlationId"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

func sendError(c *gin.Context, status int, code, message string, details interface{}) {
	correlationID, _ := c.Get("correlation_id")
	corrIDStr, _ := correlationID.(string)
	c.AbortWithStatusJSON(status, errorEnvelope{
		Error: errorBody{
			Code:          code,
			Message:       message,
			Details:       details,
			CorrelationID: corrIDStr,
		},
	})
}

// Unauthorized sends a 401 AUTH_REQUIRED error.
func Unauthorized(c *gin.Context, message string) {
	sendError(c, http.StatusUnauthorized, CodeAuthRequired, message, nil)
}

// Forbidden sends a 403 FORBIDDEN error.
func Forbidden(c *gin.Context, message string) {
	sendError(c, http.StatusForbidden, CodeForbidden, message, nil)
}

// NotFound sends a 404 NOT_FOUND error.
func NotFound(c *gin.Context, message string) {
	sendError(c, http.StatusNotFound, CodeNotFound, message, nil)
}

// NotFoundOrForbidden sends NOT_FOUND or FORBIDDEN based on anti-enumeration policy.
// When antiEnumeration is true, forbidden resources appear as NOT_FOUND.
func NotFoundOrForbidden(c *gin.Context, antiEnumeration bool, message string) {
	if antiEnumeration {
		NotFound(c, message)
	} else {
		Forbidden(c, message)
	}
}

// Conflict sends a 409 CONFLICT error.
func Conflict(c *gin.Context, message string) {
	sendError(c, http.StatusConflict, CodeConflict, message, nil)
}

// PayloadTooLarge sends a 413 PAYLOAD_TOO_LARGE error.
func PayloadTooLarge(c *gin.Context, message string) {
	sendError(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, message, nil)
}

// UnsupportedMediaType sends a 415 UNSUPPORTED_MEDIA_TYPE error.
func UnsupportedMediaType(c *gin.Context, message string) {
	sendError(c, http.StatusUnsupportedMediaType, CodeUnsupportedMediaType, message, nil)
}

// ServiceUnavailable sends a 503 BACKEND_UNAVAILABLE error.
func ServiceUnavailable(c *gin.Context, message string) {
	sendError(c, http.StatusServiceUnavailable, CodeBackendUnavailable, message, nil)
}

// InternalError sends a 500 INTERNAL_ERROR error.
func InternalError(c *gin.Context, message string) {
	sendError(c, http.StatusInternalServerError, CodeInternalError, message, nil)
}

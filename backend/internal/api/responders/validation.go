package responders

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ValidationFieldError describes a single field validation error.
type ValidationFieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError sends a 422 VALIDATION_ERROR with field-level details.
func ValidationError(c *gin.Context, fields []ValidationFieldError) {
	sendError(c, http.StatusUnprocessableEntity, CodeValidationError, "validation failed", fields)
}

// BindJSON binds the request body to obj. On failure it sends a VALIDATION_ERROR.
// Returns false if binding failed (caller should return immediately).
func BindJSON(c *gin.Context, obj interface{}) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		ValidationError(c, []ValidationFieldError{{Field: "body", Message: err.Error()}})
		return false
	}
	return true
}

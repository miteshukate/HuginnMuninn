package contract

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/huginnmuninn/dms/internal/api/responders"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.CorrelationID())
	r.GET("/ok", func(c *gin.Context) {
		responders.JSON(c, gin.H{"hello": "world"})
	})
	r.GET("/paginated", func(c *gin.Context) {
		responders.JSONPaginated(c, []string{"a", "b"}, 1, 10, 2)
	})
	r.GET("/error/auth", func(c *gin.Context) {
		responders.Unauthorized(c, "authentication required")
	})
	r.GET("/error/forbidden", func(c *gin.Context) {
		responders.Forbidden(c, "access denied")
	})
	r.GET("/error/notfound", func(c *gin.Context) {
		responders.NotFound(c, "not found")
	})
	r.GET("/error/conflict", func(c *gin.Context) {
		responders.Conflict(c, "conflict")
	})
	r.GET("/error/validation", func(c *gin.Context) {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "title", Message: "required"}})
	})
	r.GET("/error/too-large", func(c *gin.Context) {
		responders.PayloadTooLarge(c, "too large")
	})
	r.GET("/error/media-type", func(c *gin.Context) {
		responders.UnsupportedMediaType(c, "unsupported")
	})
	r.GET("/error/unavailable", func(c *gin.Context) {
		responders.ServiceUnavailable(c, "unavailable")
	})
	r.GET("/error/internal", func(c *gin.Context) {
		responders.InternalError(c, "internal error")
	})
	return r
}

func TestEnvelope_SuccessShape(t *testing.T) {
	r := setupTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Contains(t, body, "data", "response should have data key")
	assert.NotContains(t, body, "error", "success response should not have error key")
}

func TestEnvelope_PaginatedShape(t *testing.T) {
	r := setupTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/paginated", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Contains(t, body, "data")
	meta, ok := body["meta"].(map[string]interface{})
	assert.True(t, ok, "meta should be present")
	assert.Contains(t, meta, "page")
	assert.Contains(t, meta, "pageSize")
	assert.Contains(t, meta, "total")
}

func TestEnvelope_CorrelationIDHeader(t *testing.T) {
	r := setupTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	req.Header.Set("X-Correlation-Id", "test-correlation-id")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, "test-correlation-id", w.Header().Get("X-Correlation-Id"))
}

func TestEnvelope_CorrelationIDGenerated(t *testing.T) {
	r := setupTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.NotEmpty(t, w.Header().Get("X-Correlation-Id"), "correlation ID should be generated if absent")
}

func TestErrorCodes(t *testing.T) {
	r := setupTestRouter()
	tests := []struct {
		path   string
		status int
		code   string
	}{
		{"/error/auth", 401, "AUTH_REQUIRED"},
		{"/error/forbidden", 403, "FORBIDDEN"},
		{"/error/notfound", 404, "NOT_FOUND"},
		{"/error/conflict", 409, "CONFLICT"},
		{"/error/validation", 422, "VALIDATION_ERROR"},
		{"/error/too-large", 413, "PAYLOAD_TOO_LARGE"},
		{"/error/media-type", 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"/error/unavailable", 503, "BACKEND_UNAVAILABLE"},
		{"/error/internal", 500, "INTERNAL_ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.status, w.Code)

			var body map[string]interface{}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			errObj, ok := body["error"].(map[string]interface{})
			require.True(t, ok, "response should have error key")
			assert.Equal(t, tt.code, errObj["code"], "error code mismatch")
			assert.Contains(t, errObj, "message")
			assert.Contains(t, errObj, "correlationId")
		})
	}
}

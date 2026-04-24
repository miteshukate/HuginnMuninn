package contract

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/stretchr/testify/assert"
)

func setupStreamingRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.CorrelationID())
	r.GET("/stream/pdf", func(c *gin.Context) {
		c.Header("Content-Disposition", "inline")
		c.Header("Content-Type", "application/pdf")
		c.Status(http.StatusOK)
		c.Writer.Write([]byte("%PDF-1.4 mock"))
	})
	r.GET("/stream/attachment", func(c *gin.Context) {
		c.Header("Content-Disposition", `attachment; filename="file.bin"`)
		c.Header("Content-Type", "application/octet-stream")
		c.Status(http.StatusOK)
		c.Writer.Write([]byte("binary data"))
	})
	return r
}

func TestStream_NoJSONEnvelopeOnSuccess(t *testing.T) {
	r := setupStreamingRouter()
	req := httptest.NewRequest(http.MethodGet, "/stream/pdf", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "application/pdf", w.Header().Get("Content-Type"))
	// Body should be raw content, not JSON envelope
	body := w.Body.String()
	assert.NotContains(t, body, `"data"`)
	assert.NotContains(t, body, `"error"`)
}

func TestStream_ContentDispositionInline(t *testing.T) {
	r := setupStreamingRouter()
	req := httptest.NewRequest(http.MethodGet, "/stream/pdf", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, "inline", w.Header().Get("Content-Disposition"))
}

func TestStream_ContentDispositionAttachment(t *testing.T) {
	r := setupStreamingRouter()
	req := httptest.NewRequest(http.MethodGet, "/stream/attachment", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Contains(t, w.Header().Get("Content-Disposition"), "attachment")
}

func TestStream_CorrelationIDPresent(t *testing.T) {
	r := setupStreamingRouter()
	req := httptest.NewRequest(http.MethodGet, "/stream/pdf", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.NotEmpty(t, w.Header().Get("X-Correlation-Id"))
}

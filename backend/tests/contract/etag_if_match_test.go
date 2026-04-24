package contract

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupETagRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.CorrelationID())

	currentETag := "etag-v1"

	r.PATCH("/documents/:id", func(c *gin.Context) {
		ifMatch := c.GetHeader("If-Match")
		if ifMatch == "" {
			// LWW: accept without check
		} else {
			// Strip quotes
			cleaned := ifMatch
			if len(cleaned) >= 2 && cleaned[0] == '"' {
				cleaned = cleaned[1 : len(cleaned)-1]
			}
			if cleaned != currentETag {
				c.JSON(http.StatusConflict, gin.H{
					"error": gin.H{
						"code":          "CONFLICT",
						"message":       "etag mismatch",
						"correlationId": "",
					},
				})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{"id": c.Param("id"), "etag": "etag-v2", "title": "Updated"},
		})
	})
	return r
}

func TestETag_MatchSucceeds(t *testing.T) {
	r := setupETagRouter()
	req := httptest.NewRequest(http.MethodPatch, "/documents/123", nil)
	req.Header.Set("If-Match", `"etag-v1"`)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)
}

func TestETag_MismatchReturnsConflict(t *testing.T) {
	r := setupETagRouter()
	req := httptest.NewRequest(http.MethodPatch, "/documents/123", nil)
	req.Header.Set("If-Match", `"wrong-etag"`)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 409, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	errObj := body["error"].(map[string]interface{})
	assert.Equal(t, "CONFLICT", errObj["code"])
}

func TestETag_AbsentIsLWW(t *testing.T) {
	r := setupETagRouter()
	req := httptest.NewRequest(http.MethodPatch, "/documents/123", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	// No If-Match → should succeed (LWW)
	assert.Equal(t, 200, w.Code)
}

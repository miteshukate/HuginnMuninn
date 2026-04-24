package responders

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Meta holds pagination and other response metadata.
type Meta struct {
	Page     *int   `json:"page,omitempty"`
	PageSize *int   `json:"pageSize,omitempty"`
	Total    *int64 `json:"total,omitempty"`
}

// successEnvelope is the standard JSON success response.
type successEnvelope struct {
	Data interface{} `json:"data"`
	Meta *Meta       `json:"meta,omitempty"`
}

// JSON sends a standard success envelope with HTTP 200.
func JSON(c *gin.Context, data interface{}) {
	JSONWithStatus(c, http.StatusOK, data, nil)
}

// JSONCreated sends a standard success envelope with HTTP 201.
func JSONCreated(c *gin.Context, data interface{}) {
	JSONWithStatus(c, http.StatusCreated, data, nil)
}

// JSONPaginated sends a success envelope with pagination meta.
func JSONPaginated(c *gin.Context, data interface{}, page, pageSize int, total int64) {
	p := page
	ps := pageSize
	JSONWithStatus(c, http.StatusOK, data, &Meta{Page: &p, PageSize: &ps, Total: &total})
}

// JSONWithStatus sends a success envelope with a custom HTTP status.
func JSONWithStatus(c *gin.Context, status int, data interface{}, meta *Meta) {
	c.JSON(status, successEnvelope{Data: data, Meta: meta})
}

// NoContent sends a 204 No Content response.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func SendError(c *gin.Context, code int, msg string, errCode string) {
	c.JSON(code, ErrorResponse{Error: msg, Code: errCode})
}

// SendDBError replies with a generic 500 and logs the underlying error
// server-side. Raw driver errors (schema, connection internals) must never
// leak to the client.
func SendDBError(c *gin.Context, err error) {
	log.Printf("DB_ERROR on %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	SendError(c, http.StatusInternalServerError, "Internal server error", "DB_ERROR")
}

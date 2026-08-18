package handlers

import (
	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func SendError(c *gin.Context, code int, msg string, errCode string) {
	c.JSON(code, ErrorResponse{Error: msg, Code: errCode})
}

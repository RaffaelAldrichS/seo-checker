package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func CORSMiddleware(allowedOrigins string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowAll := allowedOrigins == "*"
		allowed := allowAll

		if !allowAll {
			for _, o := range strings.Split(allowedOrigins, ",") {
				if strings.TrimSpace(o) == origin {
					allowed = true
					break
				}
			}
		}

		if allowed && origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Add("Vary", "Origin")
			// Credentials only when the origin is explicitly allow-listed, never
			// when the pre-flight opens CORS to any origin.
			if !allowAll {
				c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			}
		}

		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// AuthRequired enforces a shared bearer token on all requests when one is
// configured. When token is empty the middleware is a no-op (potentially
// broader enforcement can be layered on at the reverse-proxy / network level).
func AuthRequired(apiToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if apiToken == "" {
			c.Next()
			return
		}

		authHeader := c.GetHeader("Authorization")
		// Only accept the Bearer scheme; anything else is rejected explicitly.
		if !strings.HasPrefix(authHeader, "Bearer ") {
			SendError(c, http.StatusUnauthorized, "missing or invalid bearer token", "UNAUTHORIZED")
			c.Abort()
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		// Constant-time comparison to avoid timing side channels.
		if !constantTimeEqual(token, apiToken) {
			SendError(c, http.StatusUnauthorized, "missing or invalid bearer token", "UNAUTHORIZED")
			c.Abort()
			return
		}

		c.Next()
	}
}

func constantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var v byte
	for i := 0; i < len(a); i++ {
		v |= a[i] ^ b[i]
	}
	return v == 0
}

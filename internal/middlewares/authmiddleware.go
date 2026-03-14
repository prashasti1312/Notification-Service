package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	authHeaderKey    = "Authorization"
	authScheme       = "Bearer"
	errMissingAuth   = "Authorization header is required"
	errInvalidFormat = "Invalid authorization format. Expected 'Bearer <token>'"
	errUnauthorized  = "Unauthorized"
)

// AuthCheck validates the Bearer token against the configured secret.
func AuthCheck(expectedToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader(authHeaderKey)
		if header == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": errMissingAuth})
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != authScheme {
			c.JSON(http.StatusUnauthorized, gin.H{"error": errInvalidFormat})
			c.Abort()
			return
		}

		if parts[1] != expectedToken {
			c.JSON(http.StatusUnauthorized, gin.H{"error": errUnauthorized})
			c.Abort()
			return
		}

		c.Next()
	}
}

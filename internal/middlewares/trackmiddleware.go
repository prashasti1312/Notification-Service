package middlewares

import (
	"github.com/NotificationService/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TraceMiddleware generates a unique trace ID for each request, attaches it
// to the response header and context so all downstream logs carry the same ID.
func TraceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := uuid.New().String()
		c.Header("X-Trace-Id", traceID)

		ctx := utils.WithTraceID(c.Request.Context(), traceID)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

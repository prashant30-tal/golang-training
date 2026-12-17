package server

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

func RecoveryMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {

		defer func() {
			if recovered := recover(); recovered != nil {

				logger.Error(
					"panic recovered in HTTP handler",
					"panic", recovered,
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
					"stack_trace", string(debug.Stack()),
				)

				if !c.Writer.Written() {
					c.AbortWithStatusJSON(
						http.StatusInternalServerError,
						gin.H{
							"error": "Internal server error",
						},
					)
				} else {
					c.Abort()
				}
			}
		}()

		c.Next()
	}
}

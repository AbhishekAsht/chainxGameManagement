package middleware

import (
	"gameAPI/utils"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggerMiddleware logs HTTP requests and responses with structured fields.
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)

		param := struct {
			ClientIP     string
			Method       string
			StatusCode   int
			BodySize     int
			Path         string
			Latency      time.Duration
			ErrorMessage string
		}{
			ClientIP:     c.ClientIP(),
			Method:       c.Request.Method,
			StatusCode:   c.Writer.Status(),
			BodySize:     c.Writer.Size(),
			Path:         c.Request.URL.Path,
			Latency:      latency,
			ErrorMessage: c.Errors.ByType(gin.ErrorTypePrivate).String(),
		}

		utils.Info(
			"client_ip", param.ClientIP,
			"method", param.Method,
			"status_code", param.StatusCode,
			"body_size", param.BodySize,
			"path", param.Path,
			"latency", param.Latency.String(),
			"error", param.ErrorMessage,
		)
	}
}

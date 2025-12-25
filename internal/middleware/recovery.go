package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RecoveryMiddleware recovers from panic and returns error response
// Ensures application doesn't crash on panic
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// Log error (in production should log to file or logging service)
		// fmt.Printf("Panic recovered: %v\n", recovered)

		// Return 500 Internal Server Error
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		c.Abort()
	})
}

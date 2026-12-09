package httpapi

import "github.com/gin-gonic/gin"

// fail writes the normalized API error payload.
func fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}

package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// versionHandler exposes the build version injected with -ldflags. It is
// public: the front end displays it in the footer, including on the login
// screen.
func versionHandler(v string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"version": v})
	}
}

package middleware

import (
	"net/http"
	"week-8/sessions"

	"github.com/gin-gonic/gin"
)

func RedirectIfAuthenticated() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, exists := sessions.GetSession(c); exists {
			c.Redirect(http.StatusFound, "/home")
			c.Abort()
			return
		}
		c.Next()
	}
}

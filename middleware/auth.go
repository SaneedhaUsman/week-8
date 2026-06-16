package middleware

import (
	"net/http"
	"week-8/database"
	"week-8/sessions"

	"github.com/gin-gonic/gin"
)

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionData, exists := sessions.GetSession(c)
		if !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		var user struct {
			ID     uint
			Status string
		}

		if err := database.DB.Table("users").Where("id = ?", sessionData.UserID).First(&user).Error; err != nil {
			sessions.DestroySession(c)
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		if user.Status == "blocked" {
			sessions.DestroySession(c)
			c.Redirect(http.StatusFound, "/login?error=account_blocked")
			c.Abort()
			return
		}

		c.Set("user_id", sessionData.UserID)
		c.Set("user_email", sessionData.Email)
		c.Set("user_role", sessionData.Role)
		c.Next()
	}
}

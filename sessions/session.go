package sessions

import (
	"net/http"
	"time"
	"week-8/config"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SessionData struct {
	UserID uint
	Email  string
	Role   string
}

var sessionStore = make(map[string]SessionData)

func CreateSession(c *gin.Context, data SessionData) {
	sessionToken := uuid.New().String()
	sessionStore[sessionToken] = data

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "session_id",
		Value:    sessionToken,
		HttpOnly: true,
		Secure:   config.AppConfig.Environment == "production",
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		Expires:  time.Now().Add(time.Duration(config.AppConfig.SessionDuration) * time.Hour),
	})
}

func GetSession(c *gin.Context) (*SessionData, bool) {
	cookie, err := c.Cookie("session_id")
	if err != nil {
		return nil, false
	}

	sessionData, exists := sessionStore[cookie]
	if !exists {
		return nil, false
	}
	return &sessionData, true
}

func DestroySession(c *gin.Context) {
	cookie, err := c.Cookie("session_id")
	if err == nil {
		delete(sessionStore, cookie)
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		HttpOnly: true,
		Secure:   config.AppConfig.Environment == "production",
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	})
}

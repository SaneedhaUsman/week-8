package controllers

import (
	"net/http"
	"week-8/database"
	"week-8/services"
	"week-8/sessions"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *services.AuthService
}

func NewAuthController() *AuthController {
	return &AuthController{
		authService: services.NewAuthService(database.DB),
	}
}

func (ctrl *AuthController) ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Login",
	})
}

func (ctrl *AuthController) ShowSignup(c *gin.Context) {
	c.HTML(http.StatusOK, "signup.html", gin.H{
		"title": "Sign Up",
	})
}

func (ctrl *AuthController) Signup(c *gin.Context) {
	name := c.PostForm("name")
	email := c.PostForm("email")
	password := c.PostForm("password")
	confirmPassword := c.PostForm("confirm_password")

	if name == "" || email == "" || password == "" {
		c.HTML(http.StatusBadRequest, "signup.html", gin.H{
			"error": "All fields are required",
			"title": "Sign Up",
		})
		return
	}

	if password != confirmPassword {
		c.HTML(http.StatusBadRequest, "signup.html", gin.H{
			"error": "Passwords do not match",
			"title": "Sign Up",
		})
		return
	}

	if len(password) < 6 {
		c.HTML(http.StatusBadRequest, "signup.html", gin.H{
			"error": "Password must be at least 6 characters",
			"title": "Sign Up",
		})
		return
	}

	user, err := ctrl.authService.Signup(name, email, password)
	if err != nil {
		c.HTML(http.StatusBadRequest, "signup.html", gin.H{
			"error": err.Error(),
			"title": "Sign Up",
		})
		return
	}

	sessions.CreateSession(c, sessions.SessionData{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
	})

	c.Redirect(http.StatusFound, "/home")
}

func (ctrl *AuthController) Login(c *gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")

	if email == "" || password == "" {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"error": "Email and password are required",
			"title": "Login",
		})
		return
	}

	user, err := ctrl.authService.Login(email, password)
	if err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error": err.Error(),
			"title": "Login",
		})
		return
	}

	sessions.CreateSession(c, sessions.SessionData{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
	})

	c.Redirect(http.StatusFound, "/home")
}

func (ctrl *AuthController) Logout(c *gin.Context) {
	sessions.DestroySession(c)
	c.Redirect(http.StatusFound, "/login")
}

func (ctrl *AuthController) Home(c *gin.Context) {
	userID, _ := c.Get("user_id")
	userEmail, _ := c.Get("user_email")
	userRole, _ := c.Get("user_role")

	c.HTML(http.StatusOK, "home.html", gin.H{
		"title":  "Home",
		"name":   c.Query("name"),
		"email":  userEmail,
		"role":   userRole,
		"userID": userID,
	})
}

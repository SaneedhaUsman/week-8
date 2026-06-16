package routes

import (
	"week-8/controllers"
	"week-8/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	authController := controllers.NewAuthController()
	adminController := controllers.NewAdminController()

	r.GET("/login", middleware.RedirectIfAuthenticated(), authController.ShowLogin)
	r.POST("/login", authController.Login)
	r.GET("/signup", middleware.RedirectIfAuthenticated(), authController.ShowSignup)
	r.POST("/signup", authController.Signup)

	userGroup := r.Group("/")
	userGroup.Use(middleware.AuthRequired())
	{
		userGroup.GET("/home", authController.Home)
		userGroup.GET("/logout", authController.Logout)
	}

	adminGroup := r.Group("/admin")
	adminGroup.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		adminGroup.GET("/dashboard", adminController.Dashboard)
		adminGroup.GET("/users", adminController.ListUsers)
		adminGroup.POST("/users/:id/block", adminController.BlockUser)
		adminGroup.POST("/users/:id/unblock", adminController.UnblockUser)
	}
}

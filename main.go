package main

import (
	"log"
	"week-8/config"
	"week-8/database"
	"week-8/models"
	"week-8/routes"
	"week-8/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadConfig()
	database.Connect()
	createDefaultAdmin()

	r := gin.Default()

	// Load all templates properly
	r.LoadHTMLGlob("templates/**/*.html")

	// r.LoadHTMLGlob("templates/*.html")
	// r.LoadHTMLGlob("templates/admin/*.html")

	routes.SetupRoutes(r)

	log.Printf("Server starting on port %s", config.AppConfig.Port)
	r.Run(":" + config.AppConfig.Port)
}

func createDefaultAdmin() {
	var count int64
	database.DB.Model(&models.User{}).Where("role = ?", "admin").Count(&count)

	if count == 0 {
		hashedPassword, _ := utils.HashPassword("admin123")
		admin := models.User{
			Name:     "Admin",
			Email:    "admin@example.com",
			Password: hashedPassword,
			Role:     "admin",
			Status:   "active",
		}
		database.DB.Create(&admin)
		log.Println("Default admin created: admin@example.com / admin123")
	}
}

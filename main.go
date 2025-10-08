package main

import (
	"alumni/config"
	"alumni/database"
	"alumni/route"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// Load environment variables
	config.LoadEnv()
	
	// Load app configuration
	appConfig := config.LoadAppConfig()
	
	// Connect to database
	database.ConnectDB()
	defer database.DB.Close()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Alumni Management System",
	})
	
	// CORS middleware
	app.Use(cors.New())

	// Setup routes
	route.SetupRoutes(app)

	// Start server
	log.Printf("Server starting on port %s", appConfig.Port)
	log.Fatal(app.Listen(":" + appConfig.Port))
}

package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"gym-management-backend/config"
	"gym-management-backend/routes"
)

func main() {

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment variables")
	}

	// Check JWT secret
	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("JWT_SECRET is missing. Add JWT_SECRET to your .env file")
	}

	// Connect to Neon PostgreSQL
	config.ConnectDatabase()

	// Create database tables
	config.CreateTables()

	// Create Gin router
	r := gin.Default()

	// Configure CORS for React frontend
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
			"http://127.0.0.1:5173",
			"http://localhost:5175",
			"http://127.0.0.1:5175",
		},

		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},

		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
		},

		AllowCredentials: true,
	}))

	// Register all API routes
	routes.SetupRoutes(r)

	// Get server port
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	// Start GymPro server
	log.Println("GymPro server running on port " + port)

	if err := r.Run(":" + port); err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}

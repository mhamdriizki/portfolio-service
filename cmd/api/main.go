package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/mhamdriizki/portfolio-service/internal/database"
	"github.com/mhamdriizki/portfolio-service/internal/handlers"
	"github.com/mhamdriizki/portfolio-service/internal/middleware"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize Fiber app
	app := fiber.New()

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())
	
	// Static Files
	app.Static("/uploads", "./uploads")

	// Database
	database.ConnectDB()

	// Routes
	api := app.Group("/api")
	
	// Auth
	auth := api.Group("/auth")
	auth.Post("/login", handlers.Login)
	auth.Post("/setup", handlers.SetupUser) // Remove in production

	// Public Routes
	api.Get("/projects", handlers.GetProjects)
	api.Get("/activities", handlers.GetActivities)

	// Protected Routes
	admin := api.Group("/admin", middleware.Protected())
	
	// Projects
	admin.Post("/projects", handlers.CreateProject)
	admin.Put("/projects/:id", handlers.UpdateProject)
	admin.Delete("/projects/:id", handlers.DeleteProject)

	// Activities
	admin.Post("/activities", handlers.CreateActivity)
	admin.Delete("/activities/:id", handlers.DeleteActivity)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "success",
			"message": "Server is running",
		})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Fatal(app.Listen(":" + port))
}

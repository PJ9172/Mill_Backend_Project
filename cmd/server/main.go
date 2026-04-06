package main

import (
	"log"

	"annapurna-backend/internal/database"
	"annapurna-backend/internal/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// 1. Initialize Database & Run Migrations
	database.ConnectDB()

	app := fiber.New()

	// 2. Middleware
	app.Use(logger.New()) // This will show every request in your terminal
	app.Use(cors.New())   // This allows your Flutter app to talk to this server

	// 3. Health Check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	// 4. Load your Annapurna Project Routes
	routes.SetupRoutes(app)

	// 5. Start Server
	log.Fatal(app.Listen(":3000"))
}
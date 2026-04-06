package routes

import (
	"annapurna-backend/internal/handlers"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	// Auth Routes
	auth := api.Group("/auth")
	auth.Post("/register", handlers.Register)
	auth.Post("/login", handlers.Login)

	// Admin Routes
	admin := api.Group("/admin")
	admin.Get("/users/pending", handlers.GetPendingUsers)
	admin.Put("/users/:id/approve", handlers.ApproveUser)
	admin.Get("/users", handlers.GetAllUsers)         
	admin.Put("/users/:id", handlers.UpdateUser)      
	admin.Delete("/users/:id", handlers.DeleteUser)   

	// Grains Routes
	grains := api.Group("/grains")
	grains.Get("/", handlers.GetGrains)
	grains.Post("/", handlers.CreateGrain)
	grains.Put("/:id", handlers.UpdateGrain)

	// Transactions Routes
	transactions := api.Group("/transactions")
	transactions.Post("/", handlers.CreateTransaction)
	transactions.Get("/user/:user_id", handlers.GetUserTransactions)
	transactions.Get("/", handlers.GetAllTransactions) // For owner dashboard

	// Settings Routes
    settings := api.Group("/settings")
    settings.Get("/", handlers.GetSettings)      // Public/Customer can view
    settings.Put("/", handlers.UpdateSettings)   // Owner can update
}

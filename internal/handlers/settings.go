package handlers

import (
	"annapurna-backend/internal/database"
	"annapurna-backend/internal/models"
	"github.com/gofiber/fiber/v2"
	"fmt"
)

// GetSettings - Customers and Owner need to see the UPI ID
func GetSettings(c *fiber.Ctx) error {
	var settings models.Settings
	// We always look for ID 1 as there is only one shop configuration
	if err := database.DB.First(&settings, 1).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Settings not configured yet"})
	}
	return c.JSON(settings)
}

// UpdateSettings - Only the Owner uses this
func UpdateSettings(c *fiber.Ctx) error {
	var input models.Settings
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
	}

	// DEBUG: Look at your terminal after you hit "Send" in Thunder Client
	fmt.Printf("Parsed Input: UPI=%s\n", input.OwnerUPIID)

	var settings models.Settings
	
	// Direct approach: find ID 1 or create it
	res := database.DB.First(&settings, 1)

	if res.Error != nil {
		// Doesn't exist? Create it.
		input.ID = 1
		database.DB.Create(&input)
		return c.JSON(input)
	}

	// Exists? Update specific fields manually to be 100% sure
	database.DB.Model(&settings).Updates(models.Settings{
		OwnerUPIID:      input.OwnerUPIID,
	})

	return c.JSON(settings)
}
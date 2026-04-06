package handlers

import (
	"github.com/gofiber/fiber/v2"
	"annapurna-backend/internal/database"
	"annapurna-backend/internal/models"
)

func GetGrains(c *fiber.Ctx) error {
	var grains []models.Grain
	if err := database.DB.Find(&grains).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch grains"})
	}
	return c.JSON(grains)
}

func CreateGrain(c *fiber.Ctx) error {
	var grain models.Grain
	if err := c.BodyParser(&grain); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	if err := database.DB.Create(&grain).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create grain"})
	}

	return c.Status(fiber.StatusCreated).JSON(grain)
}

func UpdateGrain(c *fiber.Ctx) error {
	id := c.Params("id")
	var grain models.Grain
	if err := database.DB.First(&grain, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Grain not found"})
	}

	var updateData models.Grain
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	grain.CurrentRate = updateData.CurrentRate
	if updateData.Type != "" {
		grain.Type = updateData.Type
	}

	if err := database.DB.Save(&grain).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update grain"})
	}

	return c.JSON(grain)
}

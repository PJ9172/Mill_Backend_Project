package handlers

import (
	"time"
	"github.com/gofiber/fiber/v2"
	"annapurna-backend/internal/database"
	"annapurna-backend/internal/models"
)

type TransactionInput struct {
	UserID  uint    `json:"user_id"`
	GrainID uint    `json:"grain_id"`
	Weight  float64 `json:"weight"`
}

func CreateTransaction(c *fiber.Ctx) error {
	var input TransactionInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	// Fetch Grain to get current rate
	var grain models.Grain
	if err := database.DB.First(&grain, input.GrainID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Grain not found"})
	}

	totalPrice := input.Weight * grain.CurrentRate

	transaction := models.Transaction{
		UserID:        input.UserID,
		GrainID:       input.GrainID,
		Weight:        input.Weight,
		TotalPrice:    totalPrice,
		Date:          time.Now(),
		PaymentStatus: "Unpaid",
	}

	if err := database.DB.Create(&transaction).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create transaction"})
	}

	// Preload relations for response
	database.DB.Preload("User").Preload("Grain").First(&transaction, transaction.ID)

	return c.Status(fiber.StatusCreated).JSON(transaction)
}

func GetUserTransactions(c *fiber.Ctx) error {
	userId := c.Params("user_id")
	var transactions []models.Transaction

	// Preload Grain data
	if err := database.DB.Preload("Grain").Where("user_id = ?", userId).Order("date desc").Limit(5).Find(&transactions).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch transactions"})
	}

	return c.JSON(transactions)
}

func GetAllTransactions(c *fiber.Ctx) error {
	var transactions []models.Transaction

	if err := database.DB.Preload("User").Preload("Grain").Order("date desc").Find(&transactions).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch all transactions"})
	}

	return c.JSON(transactions)
}

type PaymentInput struct {
	PaymentWay string `json:"paymentWay"` // "Cash" or "Online"
}

// MarkUserTransactionsPaid updates all Unpaid transactions for a user to Paid
func MarkUserTransactionsPaid(c *fiber.Ctx) error {
	userId := c.Params("user_id")
	
	var input PaymentInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	result := database.DB.Model(&models.Transaction{}).
		Where("user_id = ? AND payment_status = ?", userId, "Unpaid").
		Updates(map[string]interface{}{
			"payment_status": "Paid",
			"payment_way":    input.PaymentWay,
		})

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update transactions"})
	}

	return c.JSON(fiber.Map{
		"message": "Transactions marked as paid",
		"updatedCount": result.RowsAffected,
	})
}

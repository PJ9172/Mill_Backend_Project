package handlers

import (
	"time"
	"golang.org/x/crypto/bcrypt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"annapurna-backend/internal/database"
	"annapurna-backend/internal/models"
)

var jwtSecret = []byte("super-secret-key-change-in-prod")

type RegisterInput struct {
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Address  string `json:"address"`
	Password string `json:"password"`
}

type LoginInput struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

func Register(c *fiber.Ctx) error {
	var input RegisterInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to hash password"})
	}

	user := models.User{
		Name:         input.Name,
		Phone:        input.Phone,
		Email:        input.Email,
		Address:      input.Address,
		PasswordHash: string(hashedPassword),
		Status:       "Pending",
		Role:         "Customer",
	}

	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create user. Phone number might already exist."})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Registration successful. Awaiting admin approval."})
}

func Login(c *fiber.Ctx) error {
	var input LoginInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	var user models.User
	if err := database.DB.Where("phone = ?", input.Phone).First(&user).Error; err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	if user.Status == "Pending" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Account is awaiting approval from Annapurna Flour Mill."})
	}

	// Generate JWT Token
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString(jwtSecret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	return c.JSON(fiber.Map{
		"token": t,
		"user": fiber.Map{
			"id":     user.ID,
			"name":   user.Name,
			"phone":  user.Phone,
			"role":   user.Role,
			"status": user.Status,
		},
	})
}

func GetPendingUsers(c *fiber.Ctx) error {
	var users []models.User
	if err := database.DB.Where("status = ?", "Pending").Find(&users).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch pending users"})
	}
	return c.JSON(users)
}

func ApproveUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
	}

	user.Status = "Active"
	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to approve user"})
	}

	return c.JSON(fiber.Map{"message": "User approved successfully"})
}

// GetAllUsers - Owner can see everyone (Active & Pending)
func GetAllUsers(c *fiber.Ctx) error {
    var users []models.User
    if err := database.DB.Find(&users).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not fetch users"})
    }
    return c.JSON(users)
}

// UpdateUser - Update profile or status
func UpdateUser(c *fiber.Ctx) error {
    id := c.Params("id")
    var user models.User
    if err := database.DB.First(&user, id).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
    }

    if err := c.BodyParser(&user); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
    }

    database.DB.Save(&user)
    return c.JSON(user)
}

// DeleteUser - Remove a customer
func DeleteUser(c *fiber.Ctx) error {
    id := c.Params("id")
    if err := database.DB.Delete(&models.User{}, id).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete user"})
    }
    return c.JSON(fiber.Map{"message": "User deleted successfully"})
}
package service

import (
	"alumni/app/models"
	"alumni/app/repository"
	"alumni/utils"

	"github.com/gofiber/fiber/v2"
)

// Login handler
func Login(c *fiber.Ctx) error {
	var req models.LoginRequest

	// Parse body
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	// Ambil user dari DB
	user, err := repository.GetUserByUsername(req.Username)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "DB error"})
	}
	if user.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	// Cek password
	if !utils.CheckPassword(req.Password, user.Password) {
		return c.Status(401).JSON(fiber.Map{"error": "Wrong password"})
	}

	// Buat token
	token, _ := utils.GenerateToken(user)

	return c.JSON(models.LoginResponse{
		User:  user,
		Token: token,
	})
}

// Register handler
func Register(c *fiber.Ctx) error {
	var req models.User

	// Parse body
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	// Hash password sebelum simpan
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to hash password"})
	}
	req.Password = hashedPassword

	// Simpan ke DB
	if err := repository.CreateUser(&req); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to register user"})
	}

	return c.JSON(fiber.Map{"success": true, "message": "User registered successfully"})
}

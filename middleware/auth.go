package middleware

import (
	"alumni/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// =======================
// Middleware: AuthMiddleware
// =======================
func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")

		// Cek apakah header Authorization dikirim
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token akses diperlukan (Authorization header tidak ditemukan)",
			})
		}

		// Format wajib: "Bearer <token>"
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || !strings.EqualFold(tokenParts[0], "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Format token salah, gunakan: Bearer <token>",
			})
		}

		// Validasi token JWT
		claims, err := utils.ValidateToken(tokenParts[1])
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token tidak valid atau sudah kadaluarsa",
			})
		}

		// Simpan data dari token ke context (biar bisa diakses di handler)
		c.Locals("user_id", claims.UserID)
		c.Locals("username", claims.Username)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

// =======================
// Middleware: AdminOnly (opsional, tetap disertakan)
// =======================
func AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		roleValue := c.Locals("role")

		// Cegah panic kalau role nil atau bukan string
		role, ok := roleValue.(string)
		if !ok || role != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Hanya admin yang boleh mengakses endpoint ini",
			})
		}

		return c.Next()
	}
}

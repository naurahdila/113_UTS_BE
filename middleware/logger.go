package middleware

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		
		// Process request
		err := c.Next()
		
		// Log request details
		log.Printf("[%s] %s %s - %v - %s",
			c.Method(),
			c.Path(),
			c.IP(),
			time.Since(start),
			time.Now().Format("2006-01-02 15:04:05"),
		)
		
		return err
	}
}

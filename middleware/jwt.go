package middleware

import (
    "github.com/gofiber/fiber/v2"
    "github.com/golang-jwt/jwt/v5"
    "strings"
)

func ExtractToken(c *fiber.Ctx) (int, string, error) {
    authHeader := c.Get("Authorization")
    if authHeader == "" {
        return 0, "", fiber.ErrUnauthorized
    }

    tokenString := strings.TrimPrefix(authHeader, "Bearer ")

    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        return []byte("secret_key"), nil
    })
    if err != nil || !token.Valid {
        return 0, "", fiber.ErrUnauthorized
    }

    claims := token.Claims.(jwt.MapClaims)
    userID := int(claims["user_id"].(float64))
    role := claims["role"].(string)

    return userID, role, nil
}

package middleware

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// JWTMiddleware protects routes
func JWTMiddleware(c *fiber.Ctx) error {

	// 1. Read Authorization header
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).SendString("Missing Authorization header")
	}

	// Expected format: Bearer <token>
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return c.Status(fiber.StatusUnauthorized).SendString("Invalid Authorization format")
	}

	tokenString := parts[1]

	// 2. Parse and verify token
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.ErrUnauthorized
		}
		return []byte(os.Getenv("JWT_SECRET")), nil
	})

	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).SendString("Invalid or expired token")
	}

	// 3. Extract claims
	claims := token.Claims.(jwt.MapClaims)
	userID := claims["user_id"]

	// 4. Attach user_id to request context
	c.Locals("user_id", userID)

	// 5. Continue to next handler
	return c.Next()
}

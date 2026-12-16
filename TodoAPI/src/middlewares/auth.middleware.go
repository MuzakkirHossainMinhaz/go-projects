package middlewares

import (
	"TodoAPI/src/auth"
	"TodoAPI/src/httpx"

	"github.com/gofiber/fiber/v3"
)

func AuthMiddleware(tokenService *auth.TokenService) fiber.Handler {
	return func(c fiber.Ctx) error {
		tokenString := c.Cookies("token")
		if tokenString == "" {
			return httpx.Unauthorized(c, "Unauthorized: No token provided")
		}

		userID, err := tokenService.Parse(tokenString)
		if err != nil {
			return httpx.Unauthorized(c, "Unauthorized: Invalid token")
		}
		c.Locals("userId", userID)
		return c.Next()
	}
}

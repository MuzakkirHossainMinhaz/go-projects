package src

import (
	"TodoAPI/src/auth"
	"TodoAPI/src/config"
	"TodoAPI/src/httpx"
	"TodoAPI/src/routes"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

func App(settings config.Settings) (*fiber.App, error) {
	app := fiber.New()
	app.Use(logger.New())
	app.Use(recover.New())

	if err := config.ConnectDB(settings); err != nil {
		return nil, err
	}

	tokenService, err := auth.NewTokenService(settings.JWTKey, settings.JWTExpiration, settings.CookieSecure)
	if err != nil {
		return nil, err
	}

	app.Get("/", func(c fiber.Ctx) error {
		return httpx.Success(c, fiber.StatusOK, "Welcome to the Todo API", nil)
	})

	// Register routes
	routes.AuthRoutes(app, tokenService)
	routes.TodoRoutes(app, tokenService)

	return app, nil
}

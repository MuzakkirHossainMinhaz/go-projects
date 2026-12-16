package routes

import (
	"TodoAPI/src/auth"
	"TodoAPI/src/controllers"

	"github.com/gofiber/fiber/v3"
)

func AuthRoutes(app *fiber.App, tokenService *auth.TokenService) {
	auth := app.Group("/auth")
	auth.Post("/register", controllers.RegisterUser)
	auth.Post("/login", controllers.LoginUser(tokenService))
	auth.Post("/logout", controllers.LogoutUser(tokenService))
}

package routes

import (
	"TodoAPI/src/auth"
	"TodoAPI/src/controllers"
	"TodoAPI/src/middlewares"

	"github.com/gofiber/fiber/v3"
)

func TodoRoutes(app *fiber.App, tokenService *auth.TokenService) {
	todo := app.Group("/todos", middlewares.AuthMiddleware(tokenService))
	todo.Post("/", controllers.CreateTodo)
	todo.Get("/", controllers.GetTodos)
	todo.Put("/:id", controllers.UpdateTodo)
	todo.Patch("/:id/status", controllers.UpdateTodoStatus)
	todo.Delete("/:id", controllers.DeleteTodo)
}

package routes

import (
	"TasksAPI/internal/handlers"
	"net/http"

	"github.com/labstack/echo/v5"
)

func Register(e *echo.Echo, h *handlers.TaskHandler) {
	e.GET("/", Home)
	e.GET("/ping", Ping)

	// tasks endpoints
	e.POST("/tasks", h.CreateTask)
	e.GET("/tasks", h.GetAllTasks)
	e.GET("/tasks/:id", h.GetTask)
	e.PUT("/tasks/:id", h.UpdateTask)
	e.PUT("/tasks/:id/status", h.UpdateTaskStatus)
	e.DELETE("/tasks/:id", h.DeleteTask)
}

func Home(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "success", "message": "Welcome to The Task API!"})
}

func Ping(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "success", "message": "pong"})
}

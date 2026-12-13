package main

import (
	"TasksAPI/internal/handlers"
	"TasksAPI/internal/routes"
	"TasksAPI/internal/store"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	taskStore := store.CreateTaskStore()
	taskHandler := handlers.TaskHandler{Store: taskStore}
	routes.Register(e, &taskHandler)

	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}

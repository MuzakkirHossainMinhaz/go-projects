package handlers

import (
	"TasksAPI/internal/models"
	"TasksAPI/internal/store"
	"net/http"

	"github.com/labstack/echo/v5"
)

type TaskHandler struct {
	Store *store.TaskStore
}

func (h *TaskHandler) CreateTask(c *echo.Context) error {
	var task models.Task

	if err := c.Bind(&task); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{"status": "error", "message": "Invalid request body", "error": err.Error()})
	}

	createdTask := h.Store.Create(task)

	return c.JSON(http.StatusCreated, map[string]any{"status": "success", "message": "Task created successfully", "data": createdTask})
}

func (h *TaskHandler) GetAllTasks(c *echo.Context) error {
	tasks := h.Store.All()

	return c.JSON(http.StatusOK, map[string]any{"status": "success", "message": "Tasks retrieved successfully", "data": tasks})
}

func (h *TaskHandler) GetTask(c *echo.Context) error {
	id := c.Param("id")

	task, err := h.Store.Get(id)

	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]any{"status": "error", "message": "Task not found"})
	}

	return c.JSON(http.StatusOK, map[string]any{"status": "success", "message": "Task retrieved successfully", "data": task})
}

func (h *TaskHandler) UpdateTask(c *echo.Context) error {
	id := c.Param("id")
	var task models.Task

	if err := c.Bind(&task); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "error", "message": "Invalid request body", "error": err.Error()})
	}

	updatedTask, err := h.Store.Update(id, task)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"status": "error", "message": "Task not found", "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]any{"status": "success", "message": "Task updated successfully", "data": updatedTask})
}

func (h *TaskHandler) UpdateTaskStatus(c *echo.Context) error {
	id := c.Param("id")

	err := h.Store.UpdateStatus(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"status": "error", "message": "Task not found", "error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *TaskHandler) DeleteTask(c *echo.Context) error {
	id := c.Param("id")

	err := h.Store.Delete(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"status": "error", "message": "Task not found", "error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}

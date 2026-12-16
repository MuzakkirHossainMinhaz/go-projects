package httpx

import "github.com/gofiber/fiber/v3"

func Error(c fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"success": false,
		"message": message,
	})
}

func Success(c fiber.Ctx, status int, message string, data any) error {
	response := fiber.Map{
		"success": true,
		"message": message,
	}
	if data != nil {
		response["data"] = data
	}
	return c.Status(status).JSON(response)
}

func BadRequest(c fiber.Ctx, message string) error {
	return Error(c, fiber.StatusBadRequest, message)
}

func Unauthorized(c fiber.Ctx, message string) error {
	return Error(c, fiber.StatusUnauthorized, message)
}

func InternalServerError(c fiber.Ctx, message string) error {
	return Error(c, fiber.StatusInternalServerError, message)
}

func NotFound(c fiber.Ctx, message string) error {
	return Error(c, fiber.StatusNotFound, message)
}

func Conflict(c fiber.Ctx, message string) error {
	return Error(c, fiber.StatusConflict, message)
}

func Bind(c fiber.Ctx, destination any) error {
	if err := c.Bind().Body(destination); err != nil {
		return BadRequest(c, "Invalid request body")
	}
	return nil
}

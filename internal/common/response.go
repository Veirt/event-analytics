package common

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/veirt/event-analytics/internal/domain"
)

func JSONFail(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{
		"status":  "fail",
		"message": msg,
	})
}

func JSONError(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{
		"status":  "error",
		"message": msg,
	})
}

func JSONSuccess(c *fiber.Ctx, data any) error {
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   data,
	})
}

func JSONSuccessWithTimestamp(c *fiber.Ctx, timestamp time.Time) error {
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"status": "success",
		"ts":     timestamp.Format(time.RFC3339Nano),
	})
}

func HandleError(c *fiber.Ctx, err error) error {
	if domain.IsValidationError(err) {
		return JSONFail(c, fiber.StatusBadRequest, err.Error())
	}
	return JSONError(c, fiber.StatusInternalServerError, "internal server error")
}

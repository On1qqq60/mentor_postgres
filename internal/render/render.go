package render

import "github.com/gofiber/fiber/v2"

func Status(c *fiber.Ctx, code int) *fiber.Ctx {
	return c.Status(code)
}

func JSON(c *fiber.Ctx, data interface{}) error {
	return c.JSON(data)
}

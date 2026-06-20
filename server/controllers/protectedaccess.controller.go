package controllers

import "github.com/gofiber/fiber/v2"

func ProtectedRouteHandler(c *fiber.Ctx) error {
	// Retrieve the token from the context
	token := c.Locals("token").(string)

	return c.JSON(fiber.Map{
		"message": "Access granted",
		"token":   token,
	})
}

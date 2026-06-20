package routes

import (
	"github.com/gofiber/fiber/v2"
)

// RefreshTokenHandler generates a new access token if the refresh token is valid
func RefreshTokenHandler(c *fiber.Ctx) error {
	// Extract refresh token from the request body
	type RefreshRequest struct {
		RefreshToken string `json:"refreshToken"`
	}

	var request RefreshRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate the refresh token (implement your own logic)
	if request.RefreshToken != "valid-refresh-token" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid or expired refresh token",
		})
	}

	// Generate a new access token (replace with your own logic)
	newAccessToken := "new-valid-token"

	return c.JSON(fiber.Map{
		"accessToken": newAccessToken,
	})
}

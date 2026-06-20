package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func AccessCodeRouter(router fiber.Router) {
	api := router.Group("/v1/accesscodes")
	api.Post("/", controllers.GenerateAccessCodeEndpoint)
}

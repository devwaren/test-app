package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

// SetupRouter sets up the routes for the application

func UploadRouter(router fiber.Router) {
	api := router.Group("/uploads")
	api.Post("/video", controllers.UploadVideoHandler)
	api.Post("/music", controllers.UploadMp3Handler)
}

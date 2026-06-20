package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func ImageRouter(router fiber.Router) {

	api := router.Group("/v1/images")
	api.Post("/", controllers.UploadImageHandler)
	
}

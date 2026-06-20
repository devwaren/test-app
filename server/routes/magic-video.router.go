package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func MagicVideoRouter(router fiber.Router) {
	api := router.Group("/v1/magic-videos")

	api.Get("/", controllers.GetMagicVideos)
	api.Get("/:id", controllers.GetMagicVideo)
	api.Post("/", controllers.CreateMagicVideo)
	api.Put("/:id", controllers.UpdateMagicVideo)
	api.Delete("/:id", controllers.DeleteMagicVideo)
}

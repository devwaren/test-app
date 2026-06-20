package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func ShoutBoxRouter(router fiber.Router) {

	api := router.Group("/v1/shoutbox")
	api.Get("/", controllers.GetAllShoutBox)
	api.Get("/:id", controllers.GetShoutBoxByID)
	api.Post("/", controllers.CreateShoutBox)
	api.Put("/:id", controllers.UpdateShoutBox)
	api.Delete("/:id", controllers.DeleteShoutBox)
}

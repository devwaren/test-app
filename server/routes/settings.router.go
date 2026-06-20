package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func SettingsRouter(router fiber.Router) {
	api := router.Group("/settings")
	api.Get("/", controllers.GetSettings)
	api.Post("/", controllers.CreateSettings)
	api.Put("/:id", controllers.UpdateSetting)
}

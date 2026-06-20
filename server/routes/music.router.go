package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

// SetupRouter sets up the routes for the application

func MusicRouter(router fiber.Router) {

	api := router.Group("/v1/spotify-music")
	api.Get("/", controllers.GetAllMusic)
	api.Get("/:id", controllers.GetMusic)
	api.Post("/", controllers.CreateMusic)
	api.Put("/:id", controllers.UpdateMusic)
}

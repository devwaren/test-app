package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func RequestedSongRouter(router fiber.Router) {
	api := router.Group("/v1/requestsongs")
	api.Get("/", controllers.GetAllRequestSongs)
	api.Get("/:id", controllers.GetRequestSong)
	api.Post("/", controllers.CreateRequestSong)
	api.Put("/name/:name", controllers.UpdateRequestSong)
	api.Delete("/:id", controllers.DeleteRequestSong)
}

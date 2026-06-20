package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

// SetupRouter sets up the routes for the application
func PlayerRouter(router fiber.Router) {

	api := router

	api.Get("/video/:filename", controllers.GetVideoHandler)
	api.Get("/music/:filename", controllers.GetSongHandler)
}

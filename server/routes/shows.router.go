package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func ShowsRouter(router fiber.Router) {
	api := router.Group("/v1/shows")

	// CRUD Routes
	api.Get("/", controllers.GetShows)                    // Get all shows
	api.Get("/:id", controllers.GetShow)                  // Get show by ID
	api.Get("/name/:showName", controllers.GetByShowName) // Get show by name
	api.Post("/", controllers.CreateShow)                 // Create a new show
	api.Put("/:id", controllers.UpdateShow)               // Update show by ID
	api.Delete("/:id", controllers.DeleteShow)            // Delete show by ID
	api.Get("/nameshow/:showName", controllers.GetMagicVideosByShowName)
}

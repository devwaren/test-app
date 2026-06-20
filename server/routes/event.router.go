package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func EventRouter(router fiber.Router) {
	api := router.Group("/v1/events")

	api.Get("/", controllers.GetEvents)                 // Get all events
	api.Get("/:id", controllers.GetEvent)               // Get a specific event by ID
	api.Get("/name/:name", controllers.GetEventByTitle) // Get a specific event by name
	api.Post("/", controllers.CreateEvent)              // Create a new event
	api.Put("/:id", controllers.UpdateEvent)            // Update an existing event
	api.Delete("/:id", controllers.DeleteEvent)         // Delete an event by ID
}

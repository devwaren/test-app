package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

// SetupRouter sets up the routes for the application

func GuestRouter(router fiber.Router) {
	api := router.Group("/v1/guests")

	api.Get("/", controllers.GetGuests)
	api.Get("/:id", controllers.GetGuest)
	api.Get("/latest/now", controllers.GetLatestGuest)
	api.Post("/", controllers.CreateGuest)
	api.Put("/:id", controllers.UpdateGuest)
	api.Delete("/:id", controllers.DeleteGuest)
	api.Get("/latest/now", controllers.GetGuestByDate)
}

package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func DjsRouter(router fiber.Router) {

	api := router.Group("/v1/djs")
	api.Get("/", controllers.GetDjs)
	api.Get("/:id", controllers.GetDj)
	api.Get("/name/:firstName", controllers.GetDjByFirstName)
	api.Post("/", controllers.CreateDj)
	api.Put("/:id", controllers.UpdateDj)
	api.Delete("/:id", controllers.DeleteDj)
}

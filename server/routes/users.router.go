package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func UserRouter(router fiber.Router) {
	api := router.Group("/v1/users")

	// api.Get("/", controllers.GetUsers)
	// api.Get("/:id", controllers.GetUser)
	api.Post("/", controllers.CreateUser)
	api.Put("/:id", controllers.UpdateUser)
	api.Delete("/:id", controllers.DeleteUser)
}

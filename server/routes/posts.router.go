package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func PostsRouter(router fiber.Router) {
	api := router.Group("/v1/posts")
	api.Get("/", controllers.GetPosts)
	api.Get("/:id", controllers.GetPost)
	api.Post("/", controllers.CreatePost)
	api.Put("/:id", controllers.UpdatePost)
	api.Delete("/:id", controllers.DeletePost)
}

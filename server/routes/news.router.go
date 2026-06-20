package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func NewsRouter(router fiber.Router) {
	api := router.Group("/v1/news")
	api.Get("/", controllers.GetNews)
	api.Post("/", controllers.CreateNewsItem)
	api.Get("/:id", controllers.GetNewsItem)
	api.Get("/name/:name", controllers.GetNewsByTitle)
	api.Put("/:id", controllers.UpdateNewsItem)
	api.Delete("/:id", controllers.DeleteNews)
}

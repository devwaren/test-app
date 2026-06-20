package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func MoviesRouter(router fiber.Router) {
	api := router.Group("/v1/movies")

	api.Get("/", controllers.GetMovies)
	api.Get("/:id", controllers.GetMovie)
	api.Get("/name/:name", controllers.GetByMovieName)
	api.Get("/latest/now", controllers.GetLatestMovie)
	api.Get("/previous/all", controllers.GetPreviousMovies)
	api.Post("/", controllers.CreateMovie)
	api.Put("/:id", controllers.UpdateMovie)
	api.Delete("/:id", controllers.DeleteMovie)
}

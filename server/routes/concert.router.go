package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func ConcertRouter(router fiber.Router) {

	api := router.Group("/v1/concerts")
	api.Get("/", controllers.GetConcerts)
	api.Get("/:id", controllers.GetConcert)
	api.Get("/name/:name", controllers.GetByConcertTitle)
	api.Get("/prev/:id", controllers.GetPreviousConcerts)
	api.Post("/", controllers.CreateConcert)
	api.Put("/:id", controllers.UpdateConcert)
	api.Delete("/:id", controllers.DeleteConcert)
	api.Get("/latest/now", controllers.GetLatestConcert)
}

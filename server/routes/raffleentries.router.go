package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func RaffleEntriesRouter(router fiber.Router) {

	api := router.Group("/v1/raffleentries")
	api.Get("/", controllers.GetRaffleEntries)
	api.Get("/:id", controllers.GetRaffleEntry)
	api.Post("/", controllers.CreateRaffleEntry)
	api.Put("/:id", controllers.UpdateRaffleEntry)
	api.Delete("/:id", controllers.DeleteRaffleEntry)

}

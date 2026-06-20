package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func PollRouter(router fiber.Router) {
	api := router.Group("/v1/polls")

	// using ObjectID
	api.Post("/", controllers.CreatePoll)
	api.Get("/:id/votes", controllers.GetPollVotes)
	api.Patch("/:id/vote", controllers.UpdatePollVotes)

	// using PollName (slug-like unique field)
	api.Get("/name/:poll_name/votes", controllers.GetPollByName)
	api.Patch("/name/:poll_name/vote", controllers.UpdatePollByName)
}

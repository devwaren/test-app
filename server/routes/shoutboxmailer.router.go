package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func ShoutboxMailerRouter(router fiber.Router) {

	api := router.Group("/shoutbox-mailer")
	api.Post("/", controllers.SendAutoReplyShoutboxMailer)
}

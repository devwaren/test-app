package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func MailerRouter(router fiber.Router) {
	router.Post("/send-reply", controllers.SendAutoReplyController)
}

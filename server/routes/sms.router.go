package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func SmsRouter(router fiber.Router) {

	router.Post("/send-sms", controllers.SendSMSWithGSMModem)
}

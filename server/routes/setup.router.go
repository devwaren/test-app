package routes

import (
	"magic899-server/server/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupRouter(app *fiber.App) {

	app.Post("/v1/users/login", controllers.LoginUser)
	app.Post("/v1/users/loginpanel", controllers.LoginUserAdminPanel)
	app.Get("/images/:filename", controllers.GetImageHandler)
	play := app.Group("/play")
	PlayerRouter(play)

	api := app.Group("/api")
	ShoutboxMailerRouter(api)
	SmsRouter(api)
	UserRouter(api)
	DjsRouter(api)
	NewsRouter(api)
	ShowsRouter(api)
	AccessCodeRouter(api)
	ConcertRouter(api)
	EventRouter(api)
	GuestRouter(api)
	MusicRouter(api)
	MoviesRouter(api)
	ImageRouter(api)
	MagicVideoRouter(api)
	RequestedSongRouter(api)
	UploadRouter(api)
	RaffleEntriesRouter(api)
	ShoutBoxRouter(api)
	MailerRouter(api)
	SettingsRouter(api)
	PostsRouter(api)
	PollRouter(api)
}

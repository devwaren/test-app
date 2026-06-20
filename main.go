package main

import (
	"crypto/rand"
	"fmt"
	"magic899-server/server/controllers"
	"magic899-server/server/db"
	"magic899-server/server/routes"
	"os"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

/*
	Magic 89.9 Radio Station API

	- This is the main entry point for the Magic 89.9 Radio Station API.
	- The API is built using the Fiber web framework.
	- The API is used to manage the radio station's data, such as DJs, shows, news, and more.
	- JWT is used for authentication and authorization.
	- MongoDB is used as the database.
	- The API is deployed on Railway.
	- Required Magic Ancestral Key for some endpoints.

	Maintainer: @magic899
	Developer: Dev Waren

**/

func main() {
	// Load environment variables (for non-production)
	if os.Getenv("ENV") != "production" {
		if err := godotenv.Load(".env"); err != nil {
			panic("Error loading .env file")
		}
	}

	// Initialize MongoDB
	db.Init()

	// Initialize Fiber
	app := fiber.New(fiber.Config{
		BodyLimit: 200 * 1024 * 1024, // 200 MB
	})

	// Enable CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "https://www.magic899.com,https://demo-magic899.up.railway.app,http://localhost:8080,http://localhost:8081,https://pagead2.googlesyndication.com,https://app3.weatherwidget.org,http://localhost:5179,http://localhost:5189",
		AllowHeaders:     "Origin, Content-Type, Accept,Authorization,magic-ancestral-key",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		AllowCredentials: true,
	}))

	// CSP Middleware with Nonces
	app.Use(func(c *fiber.Ctx) error {
		// Generate a random nonce
		nonce := fmt.Sprintf("%x", cryptoRandBytes(16)) // Using a secure random generator

		// Set CSP with nonce (mirror the Vite configuration)
		csp := fmt.Sprintf(`
			default-src 'self' https://www.magic899.com https://demo-magic899.up.railway.app;
			script-src 'self'  'nonce-%s' 'strict-dynamic' https://demo-magic899.up.railway.app https://www.magic899.com https://pagead2.googlesyndication.com https://app3.weatherwidget.org/;
			script-src-elem 'self' 'nonce-%s' https://pagead2.googlesyndication.com https://www.magic899.com https://ep2.adtrafficquality.google https://www.googletagmanager.com;
			style-src "'self'" 'unsafe-inline' 'nonce-%s' https://fonts.googleapis.com https://fonts.gstatic.com https://pagead2.googlesyndication.com https://www.magic899.com https://ep2.adtrafficquality.google https://www.googletagmanager.com;
			media-src 'self' https://stream.zeno.fm https://stream-159.zeno.fm https://stream-160.zeno.fm https://stream-161.zeno.fm http://localhost:8080 https://demo-magic899.up.railway.app/;
			img-src 'self' data: https://cdn.weatherapi.com/ https://developer.accuweather.com/ https://i.ibb.co https://i.scdn.co/ https://i.ytimg.com https://image.tmdb.org https://i.scdn.co https://cdn.pixabay.com https://img.philkotse.com https://ep1.adtrafficquality.google https://pagead2.googlesyndication.com;
			font-src 'self' https://fonts.gstatic.com data:;
			connect-src 'self' https://app3.weatherwidget.org/data https://app3.weatherwidget.org/ http://api.weatherapi.com/ https://dataservice.accuweather.com/ https://api.spotify.com/ ws://localhost:24678 http://localhost:8080 https://demo-magic899.up.railway.app https://www.magic899.com https://accounts.spotify.com https://stream.zeno.fm https://stream-159.zeno.fm https://stream-160.zeno.fm https://stream-161.zeno.fm https://pagead2.googlesyndication.com/ https://ep1.adtrafficquality.google;
			frame-src 'self' https://www.youtube.com https://demo-magic899.up.railway.app https://googleads.g.doubleclick.net/ https://ep2.adtrafficquality.google/ ep2.adtrafficquality.google/1:https://www.google.com/ https://www.google.com/;
			object-src 'none';
			form-action 'self';
			child-src https://www.googletagmanager.com;
			base-uri 'self';
			frame-ancestors 'none';
		`, nonce, nonce, nonce)

		// Set the CSP header
		c.Set("Content-Security-Policy", csp)

		// Pass the nonce to the context for usage in templates or script tags
		c.Locals("nonce", nonce)
		return c.Next()
	})

	app.Post("/api", func(c *fiber.Ctx) error {
		c.Cookie(&fiber.Cookie{
			Name:     "session_token",
			Value:    "your_session_value_here",
			Secure:   true,     // Use HTTPS
			HTTPOnly: true,     // Prevent JavaScript access
			SameSite: "Strict", // CSRF protection
		})
		return c.SendString("Session cookie set!")
	})

	app.Post("/logout", func(c *fiber.Ctx) error {
		c.Cookie(&fiber.Cookie{
			Name:     "session_token",
			Value:    "",
			Expires:  time.Unix(0, 0), // Expire immediately
			HTTPOnly: true,
			Secure:   true,
			SameSite: "Strict",
		})
		return c.SendString("Session cleared!")
	})

	// Setup routes
	routes.SetupRouter(app)

	// Initialize collections for controllers
	controllers.DJCollection()
	controllers.NewsCollectionInit()
	controllers.UserCollectionInit()
	controllers.ShowsCollectionInit()
	controllers.ConcertCollectionInit()
	controllers.EventCollectionInit()
	controllers.GuestCollectionInit()
	controllers.MoviesCollectionInit()
	controllers.RequestSongCollectionInit()
	controllers.RaffleEntriesCollectionInit()
	controllers.ShoutBoxCollectionInit()
	controllers.SettingsCollectionInit()
	// Ensure 'uploads' directory exists
	uploadsDir := "./server/uploads"
	if err := os.MkdirAll(uploadsDir, os.ModePerm); err != nil {
		panic(fmt.Sprintf("Error creating uploads directory: %v", err))
	}

	// Serve static files for production
	if os.Getenv("ENV") == "production" {
		// Absolute paths for the client and admin dist directories
		clientDistDir, _ := filepath.Abs("./client/dist/client")

		// Serve static files for the client
		app.Static("/", clientDistDir)

		// SPA fallback for client
		app.Get("/*", func(c *fiber.Ctx) error {
			return c.SendFile(filepath.Join(clientDistDir, "index.html"))
		})
	}

	// Serve static files from the uploads directory
	app.Static("/uploads", "./server/uploads")

	// Start the server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port
	}

	if err := app.Listen(":" + port); err != nil {
		panic(fmt.Sprintf("Error starting server: %v", err))
	}
}

// Utility function to generate secure random bytes
func cryptoRandBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("failed to generate random bytes")
	}
	return b
}

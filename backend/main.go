package main

import (
	"financial-quest/backend/database"
	"financial-quest/backend/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors" // We need this for the browser
)

func main() {

	database.Connect()
	defer database.DB.Close()

	// Create a new Fiber app
	app := fiber.New()

	// IMPORTANT: Add CORS middleware so the frontend can talk to the backend
	app.Use(cors.New())

	api := app.Group("/api")

	// Define a test route
	api.Get("/ping", func(c *fiber.Ctx) error {
		// Return a JSON response
		return c.JSON(fiber.Map{
			"message": "pong from the Guild Master's Fiber server!",
		})
	})

	// We will add our quest logic routes here later
	// Example: app.Post("/api/onboarding", handleOnboarding)
	api.Post("/onboarding", handlers.HandleOnboarding)

	// Start the server on port 8080
	// The log will show up in your terminal
	err := app.Listen(":8080")
	if err != nil {
		panic(err)
	}
}

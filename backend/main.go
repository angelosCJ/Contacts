package main

import (
	"backend/database"
	"backend/routes"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	database.DatabaseConnection()

	app := fiber.New()

	// 2. Enable CORS (Fiber v3 uses string slices for config fields)
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))

	// 3. Updated handler signature to fiber.Ctx interface
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("📞 Phonebook API is running")
	})

	routes.ContactRoutes(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8800"
	}

	log.Fatal(app.Listen(":" + port))
}

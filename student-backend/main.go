package main

import (
	"log"

	"student-backend/config"
	"student-backend/handlers"
	"student-backend/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {

	// 1. Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// 2. Connect to services
	config.ConnectDB()
	config.ConnectRedis()

	// 3. Create Fiber app
	app := fiber.New()

	// 4. Public routes
	app.Post("/login", handlers.Login)

	// 5. Protected routes (JWT)
	protected := app.Group("/student", middleware.JWTMiddleware)
	protected.Get("/:id/marks", handlers.GetStudentMarks)
	protected.Post("/:id/marks", handlers.UpdateStudentMarks)

	// 6. Start server
	log.Println("Server running on :3000")
	log.Fatal(app.Listen(":3000"))
}

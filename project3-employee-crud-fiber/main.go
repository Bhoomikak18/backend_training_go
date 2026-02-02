package main

import (
	"log"

	"project3-employee-crud-fiber/db"
	"project3-employee-crud-fiber/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {

	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db.ConnectDB()
	if db.DB == nil {
		log.Fatal("Database not connected")
	}

	app := fiber.New()

	app.Get("/employees", handlers.GetEmployees)
	app.Get("/employees/:id", handlers.GetEmployee)
	app.Post("/employees", handlers.CreateEmployee)
	app.Put("/employees/:id", handlers.UpdateEmployee)
	app.Delete("/employees/:id", handlers.DeleteEmployee)

	log.Println("Server running on :8080")
	log.Fatal(app.Listen(":8080"))
}

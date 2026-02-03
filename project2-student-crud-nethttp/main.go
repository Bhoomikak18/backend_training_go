package main

import (
	"fmt"
	"net/http"

	"project2-student-crud-nethttp/db"
	"project2-student-crud-nethttp/handlers"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env")
		return
	}

	db.ConnectDB()
	if db.DB == nil {
		fmt.Println("DB not connected")
		return
	}

	http.HandleFunc("/students", handlers.StudentHandler)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}

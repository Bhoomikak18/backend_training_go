package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
		return
	}

	databaseUrl := os.Getenv("DATABASE_URL")
	if databaseUrl == "" {
		fmt.Println("DATABASE_URL environment variable is not set")
		return
	}

	conn, err := pgx.Connect(context.Background(), databaseUrl)
	if err != nil {
		fmt.Printf("Unable to connect to database: %v\n", err)
		return
	}

	//close the connection when main function ends
	defer conn.Close(context.Background())

	fmt.Println("Successfully connected to the database!")
}

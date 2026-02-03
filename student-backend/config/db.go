package config

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

// DB is a global PostgreSQL connection
var DB *pgx.Conn

func ConnectDB() {
	dbURL := os.Getenv("DB_URL")

	conn, err := pgx.Connect(context.Background(), dbURL)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL:", err)
	}

	DB = conn
	log.Println("PostgreSQL connected")
}

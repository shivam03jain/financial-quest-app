package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var DB *pgxpool.Pool

func Connect() {
	// We can move the godotenv logic to a /config folder later
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file")
	}

	dbURL := os.Getenv("DB_URL")
	dbpool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		panic(fmt.Sprintf("Unable to connect to database: %v\n", err))
	}
	DB = dbpool
	fmt.Println("Successfully connected to the database!")
}

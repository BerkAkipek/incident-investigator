package main

import (
	"log"
	"os"

	"github.com/BerkAkipek/incident-investigator/internal/database"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	pool, err := database.NewPostgresPool(databaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer pool.Close()

	log.Println("database connection established")
	log.Println("incident investigator API starting")
}

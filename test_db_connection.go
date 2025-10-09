package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Get database URL from environment
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		log.Fatal("DB_URL environment variable not set")
	}

	fmt.Printf("Attempting to connect to: %s\n", dsn)

	// Attempt to connect to the database
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v\n", err)
	}

	fmt.Println("Database connection successful!")

	// Test the connection
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get database instance: %v\n", err)
	}

	// Ping the database
	err = sqlDB.Ping()
	if err != nil {
		log.Fatalf("Failed to ping database: %v\n", err)
	}

	fmt.Println("Database ping successful!")

	// Close the connection
	sqlDB.Close()
	fmt.Println("Connection closed.")
}
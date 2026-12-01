package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/mrezaaminii/crypto-gateway/internal/infrastructure/postgres"
	"github.com/mrezaaminii/crypto-gateway/internal/infrastructure/postgres/seeder"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_ = godotenv.Load()

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	defer cancel()

	pool, err := postgres.NewConnection(ctx, databaseURL)

	if err != nil {
		return err
	}

	defer pool.Close()

	log.Println("PostgreSQL connected successfully")

	if err := seeder.Run(ctx, pool); err != nil {
		return err
	}

	log.Println("Database seeded successfully")

	return nil
}

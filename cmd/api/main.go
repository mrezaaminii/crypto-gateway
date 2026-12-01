package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/mrezaaminii/crypto-gateway/internal/app/query"
	"github.com/mrezaaminii/crypto-gateway/internal/bootstrap"
	"github.com/mrezaaminii/crypto-gateway/internal/infrastructure/postgres"

	httptransport "github.com/mrezaaminii/crypto-gateway/internal/transport/http"
	"github.com/mrezaaminii/crypto-gateway/internal/transport/http/handler"
)

func main() {
	_ = godotenv.Load()

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	port := os.Getenv("APP_PORT")

	if port == "" {
		port = "8080"
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	pool, err := postgres.NewConnection(ctx, databaseURL)

	cancel()

	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	log.Println("PostgreSQL connected successfully")

	assetRepo := postgres.NewAssetRepository(pool)
	networkRepo := postgres.NewNetworkRepository(pool)

	chainCtx, chainCancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	registry, cleanup, err := bootstrap.InitializeChains(
		chainCtx,
		networkRepo,
	)

	chainCancel()

	if err != nil {
		log.Printf("Initialize chains failed: %v", err)
		return
	}

	defer cleanup()

	log.Println("Blockchain adapters initialized successfully")

	getBalanceHandler := query.NewGetBalanceHandler(
		assetRepo,
		networkRepo,
		registry,
	)

	balanceHandler := handler.NewBalanceHandler(
		getBalanceHandler,
	)

	router := httptransport.NewRouter(balanceHandler)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           http.TimeoutHandler(router, 15*time.Second, `{"message":"Request timed out"}`),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("HTTP server listening on port %s", port)

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Printf("HTTP server failed: %v", err)
	}
}

package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"
	"webhook-delivery-engine/config"
	"webhook-delivery-engine/routers"
)

func main() {
	cfg, err := config.LoadDotEnv()
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := config.Connect(ctx, cfg.DB)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	slog.Info("Connected to PostgreSQL")
	slog.Info("Database pool",
    "maximum", pool.Config().MaxConns,
    "current", pool.Stat().TotalConns(),
)
	appPort, _ := strconv.Atoi(os.Getenv("PORT"))
	
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", routers.HealthCheck)
	mux.HandleFunc("GET /health", routers.HealthCheck)

	
	slog.Info(fmt.Sprintf("Starting HTTP server on port %s",os.Getenv("PORT")))

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", appPort), mux))

}


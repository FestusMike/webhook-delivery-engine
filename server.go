package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"webhook-delivery-engine/config"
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

}
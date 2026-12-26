package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"
	"webhook-delivery-engine/config"
	"webhook-delivery-engine/config/middleware"
	"webhook-delivery-engine/handlers"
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

	mainMux := http.NewServeMux()
	versionedMux := http.NewServeMux()
	mainMux.Handle("/v1/", http.StripPrefix("/v1", versionedMux))

	mainMux.HandleFunc("GET /health", handlers.HealthCheck)

	versionedMux.HandleFunc("POST /webhooks", func(response http.ResponseWriter, request *http.Request) {
		handlers.CreateWebhook(response, request, pool)
	})
	versionedMux.HandleFunc("GET /webhooks", func(response http.ResponseWriter, request *http.Request) {
		handlers.ListWebhooks(response, request, pool)
	})
	versionedMux.HandleFunc("GET /webhooks/{id}", func(response http.ResponseWriter, request *http.Request) {
		handlers.GetWebhook(response, request, pool)
	})
	versionedMux.HandleFunc("PATCH /webhooks/{id}", func(response http.ResponseWriter, request *http.Request) {
		handlers.UpdateWebhook(response, request, pool)
	})
	versionedMux.HandleFunc("DELETE /webhooks/{id}", func(response http.ResponseWriter, request *http.Request) {
		handlers.DeleteWebhook(response, request, pool)
	})

	versionedMux.HandleFunc("POST /events", func(response http.ResponseWriter, request *http.Request) {
		handlers.CreateEvent(response, request, pool)
	})
	versionedMux.HandleFunc("GET /events", func(response http.ResponseWriter, request *http.Request) {
		handlers.ListEvents(response, request, pool)
	})
	versionedMux.HandleFunc("GET /events/{id}", func(response http.ResponseWriter, request *http.Request) {
		handlers.GetEvent(response, request, pool)
	})

	slog.Info(fmt.Sprintf("Starting HTTP server on port %d", cfg.App.Port))

	serverHandler := middleware.LimitRequestBody(mainMux, cfg.App.MaxRequestBodyBytes)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", cfg.App.Port), serverHandler))
}

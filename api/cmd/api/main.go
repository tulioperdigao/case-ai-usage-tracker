package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/handler"
	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/middleware"
	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/repository"
	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/service"
)

func main() {
	repo, err := repository.NewEventRepository(
		context.Background(),
		envOrDefault("DYNAMODB_ENDPOINT", "http://localhost:4566"),
		envOrDefault("DYNAMODB_TABLE", "consumption_events"),
		envOrDefault("DYNAMODB_EVENT_IDS_TABLE", "event_ids"),
		envOrDefault("AWS_REGION", "us-east-1"),
	)

	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "pong")
	})

	eventService := service.NewEventService(repo)

	mux.HandleFunc("GET /health", handler.Health(repo))
	mux.HandleFunc("POST /events", handler.CreateEvent(eventService))
	mux.HandleFunc("GET /developers/{developer_id}/events", handler.ListEvents(eventService))
	mux.HandleFunc("GET /developers/{developer_id}/summary", handler.GetSummary(eventService))

	port := envOrDefault("PORT", "8080")

	log.Printf("API running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, middleware.RequestLogger(mux)))
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

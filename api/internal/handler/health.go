package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/repository"
)

func Health(repo *repository.EventRepository) http.HandlerFunc {
	return func(writer http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 3*time.Second)
		defer cancel()

		writer.Header().Set("Content-Type", "application/json")

		if err := repo.Health(ctx); err != nil {
			log.Printf("DynamoDB health check failed: %v", err)

			writer.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(writer).Encode(map[string]string{
				"status": "unavailable",
			})
			return
		}

		writer.WriteHeader(http.StatusOK)
		json.NewEncoder(writer).Encode(map[string]string{
			"status": "ok",
		})
	}
}

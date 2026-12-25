package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/model"
	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/service"
)

type ValidationResponse struct {
	Errors []service.ValidationError `json:"errors"`
}

func CreateEvent(eventService *service.EventService) http.HandlerFunc {
	return func(writer http.ResponseWriter, req *http.Request) {
		var event model.Event

		writer.Header().Set("Content-Type", "application/json")

		err := json.NewDecoder(req.Body).Decode(&event)

		if err != nil {
			writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(writer).Encode(map[string]string{
				"error": "JSON inválido",
			})
			return
		}

		validationErrors, err := eventService.Create(req.Context(), event)

		if len(validationErrors) > 0 {
			writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(writer).Encode(ValidationResponse{
				Errors: validationErrors,
			})
			return
		}

		if err != nil {
			log.Printf("Failed to save event: %v", err)

			writer.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(writer).Encode(map[string]string{
				"error": "Erro ao salvar evento",
			})
			return
		}

		writer.WriteHeader(http.StatusCreated)
		json.NewEncoder(writer).Encode(event)
	}
}

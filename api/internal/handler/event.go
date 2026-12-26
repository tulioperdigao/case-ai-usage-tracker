package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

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

		if errors.Is(err, model.ErrDuplicateEvent) {
			writer.WriteHeader(http.StatusConflict)

			json.NewEncoder(writer).Encode(map[string]string{
				"error": "Evento já registrado",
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

func ListEvents(eventService *service.EventService) http.HandlerFunc {
	return func(writer http.ResponseWriter, req *http.Request) {
		writer.Header().Set("Content-Type", "application/json")

		developerID := req.PathValue("developer_id")
		limitParam := req.URL.Query().Get("limit")
		limit := 20

		if req.URL.Query().Has("limit") {
			parsedLimit, err := strconv.Atoi(limitParam)

			if err != nil || parsedLimit < 1 || parsedLimit > 100 {
				writer.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(writer).Encode(map[string]string{
					"error": "O limite deve ser um inteiro entre 1 e 100",
				})
				return
			}

			limit = parsedLimit
		}

		events, err := eventService.ListByDeveloper(req.Context(), developerID, int32(limit))
		if err != nil {
			log.Printf("Falha ao listar eventos: %v", err)
			writer.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(writer).Encode(map[string]string{
				"error": "Erro ao listar eventos",
			})
			return
		}

		if len(events) == 0 {
			writer.WriteHeader(http.StatusNotFound)
			json.NewEncoder(writer).Encode(map[string]string{
				"error": "Nenhum evento encontrado para o desenvolvedor",
			})
			return
		}

		json.NewEncoder(writer).Encode(map[string][]model.Event{
			"items": events,
		})
	}
}

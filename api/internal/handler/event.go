package handler

import (
	"encoding/json"
	"net/http"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/model"
	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/service"
)

type ValidationResponse struct {
	Errors []service.ValidationError `json:"errors"`
}

func CreateEvent(writer http.ResponseWriter, req *http.Request) {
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

	validationErrors := service.ValidateEvent(event)

	if len(validationErrors) > 0 {
		writer.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(writer).Encode(ValidationResponse{
			Errors: validationErrors,
		})
		return
	}

	writer.WriteHeader(http.StatusNotImplemented)
	json.NewEncoder(writer).Encode(map[string]string{
		"message": "Persistência ainda não implementada",
	})
}

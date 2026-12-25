package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/service"
)

func GetSummary(eventService *service.EventService) http.HandlerFunc {
	return func(writer http.ResponseWriter, req *http.Request) {
		writer.Header().Set("Content-Type", "application/json")

		developerID := req.PathValue("developer_id")
		month := time.Now().UTC().Format("2006-01")

		if req.URL.Query().Has("month") {
			month = req.URL.Query().Get("month")

			if _, err := time.Parse("2006-01", month); err != nil {
				writer.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(writer).Encode(map[string]string{
					"error": "O mês deve estar no formato YYYY-MM",
				})
				return
			}
		}

		summary, err := eventService.GetSummary(req.Context(), developerID, month)

		if errors.Is(err, service.ErrDeveloperNotFound) {
			writer.WriteHeader(http.StatusNotFound)
			json.NewEncoder(writer).Encode(map[string]string{
				"error": "Nenhum evento encontrado para o desenvolvedor",
			})
			return
		}

		if err != nil {
			log.Printf("Falha ao gerar resumo: %v", err)
			writer.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(writer).Encode(map[string]string{
				"error": "Erro ao gerar resumo",
			})
			return
		}

		json.NewEncoder(writer).Encode(summary)
	}
}

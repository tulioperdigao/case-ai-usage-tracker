package service

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/model"
)

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func ValidateEvent(event model.Event) []ValidationError {
	validationErrors := []ValidationError{}

	if _, err := uuid.Parse(event.EventID); err != nil || len(event.EventID) != 36 {
		validationErrors = append(
			validationErrors,
			ValidationError{
				Field:   "event_id",
				Message: "deve ser um UUID válido",
			},
		)
	}

	if strings.TrimSpace(event.DeveloperID) == "" {
		validationErrors = append(
			validationErrors,
			ValidationError{
				Field:   "developer_id",
				Message: "Developer ID é obrigatório",
			},
		)
	}

	switch event.Tool {
	case "devin", "copilot", "bedrock":
		// Ferramenta válida
	default:
		validationErrors = append(
			validationErrors,
			ValidationError{
				Field:   "tool",
				Message: "Ferramenta inválida, deve ser um de: devin, copilot, bedrock",
			},
		)
	}

	if event.Quantity <= 0 {
		validationErrors = append(
			validationErrors,
			ValidationError{
				Field:   "quantity",
				Message: "deve ser maior que 0",
			},
		)
	}

	if event.CostUSD < 0 {
		validationErrors = append(
			validationErrors,
			ValidationError{
				Field:   "cost_usd",
				Message: "deve ser maior ou igual a 0",
			},
		)
	}

	timestamp, err := time.Parse(time.RFC3339, event.Timestamp)

	if err != nil {
		validationErrors = append(
			validationErrors,
			ValidationError{
				Field:   "timestamp",
				Message: "deve ser uma data válida",
			},
		)
	} else if timestamp.After(time.Now()) {
		validationErrors = append(
			validationErrors,
			ValidationError{
				Field:   "timestamp",
				Message: "não pode estar no futuro",
			},
		)
	}

	return validationErrors
}

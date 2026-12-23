package service

import (
	"testing"
	"time"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/model"
)

func TestValidateEventValid(t *testing.T) {
	event := model.Event{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    12.5,
		CostUSD:     28.13,
		Timestamp:   time.Now().Add(-time.Hour).UTC().Format(time.RFC3339),
	}

	errors := ValidateEvent(event)

	if len(errors) != 0 {
		t.Fatalf("esperava nenhum erro, recebeu: %v", errors)
	}
}

func TestValidateEventInvalid(t *testing.T) {
	event := model.Event{
		EventID:     "abc",
		DeveloperID: "",
		Tool:        "chatgpt",
		Quantity:    0,
		CostUSD:     -10.0,
		Timestamp:   "abc",
	}

	errors := ValidateEvent(event)

	if len(errors) != 6 {
		t.Fatalf("esperava 6 erros, recebeu: %v", errors)
	}
}

func TestValidateEventInvalidTimestamp(t *testing.T) {
	event := model.Event{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    12.5,
		CostUSD:     28.13,
		Timestamp:   "abc",
	}

	errors := ValidateEvent(event)

	if len(errors) != 1 {
		t.Fatalf("esperava 1 erro, recebeu: %v", errors)
	}
}

func TestValidateEventZeroCost(t *testing.T) {
	event := model.Event{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    12.5,
		CostUSD:     0,
		Timestamp:   time.Now().Add(-time.Hour).UTC().Format(time.RFC3339),
	}

	errors := ValidateEvent(event)

	if len(errors) != 0 {
		t.Fatalf("esperava nenhum erro, recebeu: %v", errors)
	}
}

func TestValidateEventFutureTimestamp(t *testing.T) {
	event := model.Event{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    12.5,
		CostUSD:     28.13,
		Timestamp:   time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
	}

	errors := ValidateEvent(event)

	if len(errors) != 1 {
		t.Fatalf("esperava 1 erro, recebeu: %v", errors)
	}
}

package service

import (
	"math"
	"testing"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/model"
)

func TestCalculateSummaryMultipleTools(t *testing.T) {
	firstEvent := model.Event{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    12.5,
		CostUSD:     28.13,
		Timestamp:   "2026-12-15T12:00:00.000000000Z",
	}

	secondEvent := model.Event{
		EventID:     "9f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "copilot",
		Quantity:    20.0,
		CostUSD:     0.80,
		Timestamp:   "2026-12-15T15:00:00.000000000Z",
	}

	thirdEvent := model.Event{
		EventID:     "af14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    5.0,
		CostUSD:     10.00,
		Timestamp:   "2026-12-15T14:00:00.000000000Z",
	}

	summary := CalculateSummary(
		"dev-123",
		"2026-12",
		[]model.Event{firstEvent, secondEvent, thirdEvent},
	)

	if summary.TotalEvents != 3 {
		t.Fatalf("esperava 3 eventos, recebeu: %v", summary.TotalEvents)
	}

	if math.Abs(summary.TotalCostUSD-38.93) > 0.000001 {
		t.Fatalf("esperava 38.93, recebeu: %v", summary.TotalCostUSD)
	}

	if summary.ByTool["devin"].Quantity != 17.5 {
		t.Fatalf("esperava a quantidade de uso do devin fosse 17.5, recebeu: %v", summary.ByTool["devin"].Quantity)
	}

	if math.Abs(summary.ByTool["devin"].CostUSD-38.13) > 0.000001 {
		t.Fatalf("esperava custo de 38.13, recebeu: %v", summary.ByTool["devin"].CostUSD)
	}

	if summary.ByTool["devin"].Events != 2 {
		t.Fatalf("esperava a quantidade de eventos do devin fosse 2, recebeu: %v", summary.ByTool["devin"].Events)
	}

	if summary.ByTool["copilot"].Quantity != 20.0 {
		t.Fatalf("esperava a quantidade de uso do copilot fosse 20.0, recebeu: %v", summary.ByTool["copilot"].Quantity)
	}

	if math.Abs(summary.ByTool["copilot"].CostUSD-0.80) > 0.000001 {
		t.Fatalf("esperava custo de 0.80, recebeu: %v", summary.ByTool["copilot"].CostUSD)
	}

	if summary.ByTool["copilot"].Events != 1 {
		t.Fatalf("esperava a quantidade de eventos do copilot fosse 1, recebeu: %v", summary.ByTool["copilot"].Events)
	}

	if summary.LastActivity == nil {
		t.Fatal("esperava uma última atividade, recebeu nil")
	}

	if *summary.LastActivity != secondEvent.Timestamp {
		t.Fatalf(
			"esperava %v, recebeu: %v",
			secondEvent.Timestamp,
			*summary.LastActivity,
		)
	}
}

func TestCalculateSummaryEmpty(t *testing.T) {
	summary := CalculateSummary("dev-123", "2026-12", []model.Event{})

	if summary.TotalEvents != 0 {
		t.Fatalf("esperava nenhum evento, recebeu: %v", summary.TotalEvents)
	}

	if summary.TotalCostUSD != 0 {
		t.Fatalf("esperava custo zero, recebeu: %v", summary.TotalCostUSD)
	}

	if len(summary.ByTool) != 0 {
		t.Fatal("esperava nenhuma ferramenta")
	}

	if summary.LastActivity != nil {
		t.Fatal("esperava última atividade nula")
	}
}

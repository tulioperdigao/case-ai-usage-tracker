package service

import (
	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/model"
)

func CalculateSummary(
	developerID string,
	month string,
	events []model.Event,
) model.Summary {
	summary := model.Summary{
		DeveloperID:  developerID,
		Month:        month,
		TotalCostUSD: 0,
		TotalEvents:  0,
		ByTool:       make(map[string]model.ToolSummary),
		LastActivity: nil,
	}

	for _, event := range events {
		if summary.LastActivity == nil || event.Timestamp > *summary.LastActivity {
			summary.LastActivity = &event.Timestamp
		}

		summary.TotalCostUSD += event.CostUSD
		summary.TotalEvents++

		toolSummary := summary.ByTool[event.Tool]
		toolSummary.Quantity += event.Quantity
		toolSummary.CostUSD += event.CostUSD
		toolSummary.Events++
		summary.ByTool[event.Tool] = toolSummary
	}

	return summary
}

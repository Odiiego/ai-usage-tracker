package service

import (
	"context"
	"math"
	"time"

	"ai-usage-tracker/api/internal/domain"
)

type ToolSummary struct {
	Quantity   float64
	CostMicros int64
	Events     int
}

type Summary struct {
	TotalCostMicros int64
	TotalEvents     int
	ByTool          map[domain.Tool]ToolSummary
	LastActivity    time.Time // zero quando o mês não tem eventos
}

func Summarize(events []domain.Event) Summary {
	summary := Summary{ByTool: map[domain.Tool]ToolSummary{
		domain.ToolDevin:   {},
		domain.ToolCopilot: {},
		domain.ToolBedrock: {},
	}}

	for _, e := range events {
		summary.TotalEvents++
		summary.TotalCostMicros += e.CostMicros

		tool := summary.ByTool[e.Tool]
		tool.Events++
		tool.CostMicros += e.CostMicros
		tool.Quantity += e.Quantity
		summary.ByTool[e.Tool] = tool

		if e.Timestamp.After(summary.LastActivity) {
			summary.LastActivity = e.Timestamp
		}
	}

	for name, tool := range summary.ByTool {
		tool.Quantity = math.Round(tool.Quantity*1e6) / 1e6
		summary.ByTool[name] = tool
	}
	return summary
}

func (s *Events) Summary(ctx context.Context, developerID, month string) (summary Summary, found bool, err error) {
	events, err := s.store.ListByPeriod(ctx, developerID, month)
	if err != nil {
		return Summary{}, false, err
	}
	if len(events) == 0 {
		existing, _, err := s.store.ListByDeveloper(ctx, developerID, 1, "")
		if err != nil || len(existing) == 0 {
			return Summary{}, false, err
		}
	}
	return Summarize(events), true, nil
}

package service

import (
	"testing"
	"time"

	"ai-usage-tracker/api/internal/domain"
)

func TestSummarize(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 10, 0, 0, 0, time.UTC) }
	events := []domain.Event{
		{Tool: domain.ToolDevin, Quantity: 0.1, CostMicros: 100_000, Timestamp: day(15)},
		{Tool: domain.ToolDevin, Quantity: 0.2, CostMicros: 200_000, Timestamp: day(20)},
		{Tool: domain.ToolCopilot, Quantity: 15, CostMicros: 600_000, Timestamp: day(10)},
	}

	got := Summarize(events)

	if got.TotalEvents != 3 || got.TotalCostMicros != 900_000 {
		t.Errorf("totais: %d eventos, %d micros", got.TotalEvents, got.TotalCostMicros)
	}
	devin := ToolSummary{Quantity: 0.3, CostMicros: 300_000, Events: 2}
	if got.ByTool[domain.ToolDevin] != devin {
		t.Errorf("devin: recebeu %+v", got.ByTool[domain.ToolDevin])
	}
	if !got.LastActivity.Equal(day(20)) {
		t.Errorf("última atividade: recebeu %s", got.LastActivity)
	}
}

func TestSummarizeEmpty(t *testing.T) {
	got := Summarize(nil)

	if got.TotalEvents != 0 || len(got.ByTool) != 3 || !got.LastActivity.IsZero() {
		t.Errorf("resumo vazio inesperado: %+v", got)
	}
}

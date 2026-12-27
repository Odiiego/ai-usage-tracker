package handler

import (
	"log/slog"
	"net/http"
	"time"

	"ai-usage-tracker/api/internal/service"
)

const monthLayout = "2006-01"

type toolResponse struct {
	Quantity float64 `json:"quantity"`
	CostUSD  float64 `json:"cost_usd"`
	Events   int     `json:"events"`
}

type summaryResponse struct {
	DeveloperID  string                  `json:"developer_id"`
	Month        string                  `json:"month"`
	TotalCostUSD float64                 `json:"total_cost_usd"`
	TotalEvents  int                     `json:"total_events"`
	ByTool       map[string]toolResponse `json:"by_tool"`
	LastActivity *string                 `json:"last_activity"`
}

func GetSummary(events *service.Events, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		month := r.URL.Query().Get("month")
		if month == "" {
			month = time.Now().UTC().Format(monthLayout)
		}
		if _, err := time.Parse(monthLayout, month); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Errors: []service.FieldError{{Field: "month", Message: "use o formato 2026-12"}},
			})
			return
		}

		id, ok := developerID(w, r)
		if !ok {
			return
		}
		summary, found, err := events.Summary(r.Context(), id, month)
		if err != nil {
			logger.Error("montar resumo", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
			return
		}
		if !found {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "nenhum evento para este developer"})
			return
		}

		response := summaryResponse{
			DeveloperID:  id,
			Month:        month,
			TotalCostUSD: float64(summary.TotalCostMicros) / 1_000_000,
			TotalEvents:  summary.TotalEvents,
			ByTool:       map[string]toolResponse{},
		}
		for name, tool := range summary.ByTool {
			response.ByTool[string(name)] = toolResponse{
				Quantity: tool.Quantity,
				CostUSD:  float64(tool.CostMicros) / 1_000_000,
				Events:   tool.Events,
			}
		}
		if !summary.LastActivity.IsZero() {
			last := summary.LastActivity.Format(time.RFC3339Nano)
			response.LastActivity = &last
		}
		writeJSON(w, http.StatusOK, response)
	}
}

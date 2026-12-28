package handler

import (
	"log/slog"
	"net/http"
	"time"

	"ai-usage-tracker/api/internal/service"
)

type dayResponse struct {
	Date    string  `json:"date"`
	Events  int     `json:"events"`
	CostUSD float64 `json:"cost_usd"`
}

type activityResponse struct {
	DeveloperID string        `json:"developer_id"`
	Year        string        `json:"year"`
	Days        []dayResponse `json:"days"`
}

func GetActivity(events *service.Events, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		year := r.URL.Query().Get("year")
		if year == "" {
			year = time.Now().UTC().Format("2006")
		}
		if _, err := time.Parse("2006", year); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Errors: []service.FieldError{{Field: "year", Message: "use o formato 2026"}},
			})
			return
		}
		id, ok := developerID(w, r)
		if !ok {
			return
		}

		days, found, err := events.Activity(r.Context(), id, year)
		if err != nil {
			logger.Error("montar atividade", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
			return
		}
		if !found {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "nenhum evento para este developer"})
			return
		}

		response := activityResponse{DeveloperID: id, Year: year, Days: make([]dayResponse, 0, len(days))}
		for _, day := range days {
			response.Days = append(response.Days, dayResponse{
				Date:    day.Date,
				Events:  day.Events,
				CostUSD: float64(day.CostMicros) / 1_000_000,
			})
		}
		writeJSON(w, http.StatusOK, response)
	}
}

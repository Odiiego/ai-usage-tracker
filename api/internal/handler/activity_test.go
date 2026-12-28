package handler

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/domain"
	"ai-usage-tracker/api/internal/service"
)

func TestGetActivity(t *testing.T) {
	one := []domain.Event{{CostMicros: 1_000_000, Timestamp: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)}}
	tests := []struct {
		name   string
		url    string
		events []domain.Event
		status int
		body   string
	}{
		{"dias do ano", "/developers/dev-1/activity?year=2026", one, http.StatusOK, `"date":"2026-12-15"`},
		{"ano inválido", "/developers/dev-1/activity?year=26", one, http.StatusBadRequest, `"field":"year"`},
		{"developer sem eventos", "/developers/dev-9/activity?year=2026", nil, http.StatusNotFound, "nenhum evento"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("GET /developers/{id}/activity", GetActivity(service.NewEvents(fakeStore{events: tt.events}), slog.Default()))
			recorder := httptest.NewRecorder()

			mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tt.url, nil))

			if recorder.Code != tt.status || !strings.Contains(recorder.Body.String(), tt.body) {
				t.Fatalf("recebeu %d %s", recorder.Code, recorder.Body)
			}
		})
	}
}

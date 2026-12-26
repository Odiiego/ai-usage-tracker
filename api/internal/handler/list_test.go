package handler

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-usage-tracker/api/internal/domain"
	"ai-usage-tracker/api/internal/service"
)

// fakeStore substitui o DynamoDB nos testes.
type fakeStore struct {
	events []domain.Event
}

func (f fakeStore) Save(context.Context, domain.Event) error { return nil }

func (f fakeStore) ListByDeveloper(context.Context, string, int32) ([]domain.Event, error) {
	return f.events, nil
}

func (f fakeStore) ListByMonth(context.Context, string, string) ([]domain.Event, error) {
	return f.events, nil
}

func TestListEventsStatus(t *testing.T) {
	one := []domain.Event{{ID: "1"}}
	tests := []struct {
		name   string
		url    string
		events []domain.Event
		status int
	}{
		{"com eventos", "/developers/dev-123/events", one, http.StatusOK},
		{"sem eventos", "/developers/dev-999/events", nil, http.StatusNotFound},
		{"limit não numérico", "/developers/dev-123/events?limit=abc", one, http.StatusBadRequest},
		{"limit zero", "/developers/dev-123/events?limit=0", one, http.StatusBadRequest},
		{"limit acima do máximo", "/developers/dev-123/events?limit=101", one, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events := service.NewEvents(fakeStore{events: tt.events})
			mux := http.NewServeMux()
			mux.HandleFunc("GET /developers/{id}/events", ListEvents(events, slog.Default()))
			recorder := httptest.NewRecorder()

			mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tt.url, nil))

			if recorder.Code != tt.status {
				t.Fatalf("esperava %d, recebeu %d", tt.status, recorder.Code)
			}
		})
	}
}

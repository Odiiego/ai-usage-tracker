package handler

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ai-usage-tracker/api/internal/domain"
	"ai-usage-tracker/api/internal/service"
)

// fakeStore substitui o DynamoDB nos testes.
type fakeStore struct {
	events []domain.Event
	next   string
	err    error
}

func (f fakeStore) Save(context.Context, domain.Event) error { return nil }

func (f fakeStore) ListByDeveloper(context.Context, string, int32, string) ([]domain.Event, string, error) {
	return f.events, f.next, f.err
}

func (f fakeStore) ListByPeriod(context.Context, string, string) ([]domain.Event, error) {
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
		{"developer longo demais", "/developers/" + strings.Repeat("a", 129) + "/events", one, http.StatusBadRequest},
		{"developer com barra", "/developers/time%2Fana/events", one, http.StatusBadRequest},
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

func TestListEventsPagination(t *testing.T) {
	tests := []struct {
		name   string
		url    string
		store  fakeStore
		status int
		body   string
	}{
		{"devolve o token", "/developers/dev-123/events",
			fakeStore{events: []domain.Event{{ID: "1"}}, next: "abc"}, http.StatusOK, `"next_token":"abc"`},
		{"página vazia não é 404", "/developers/dev-123/events?next_token=abc",
			fakeStore{}, http.StatusOK, `{"items":[]}`},
		{"token inválido", "/developers/dev-123/events?next_token=xyz",
			fakeStore{err: domain.ErrInvalidToken}, http.StatusBadRequest, `"field":"next_token"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("GET /developers/{id}/events", ListEvents(service.NewEvents(tt.store), slog.Default()))
			recorder := httptest.NewRecorder()

			mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tt.url, nil))

			if recorder.Code != tt.status || !strings.Contains(recorder.Body.String(), tt.body) {
				t.Fatalf("recebeu %d %s", recorder.Code, recorder.Body)
			}
		})
	}
}

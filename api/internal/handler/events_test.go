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

// duplicateStore recusa toda gravação como repetida.
type duplicateStore struct{ fakeStore }

func (duplicateStore) Save(context.Context, domain.Event) error {
	return domain.ErrDuplicateEvent
}

func TestCreateEventDuplicate(t *testing.T) {
	body := `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123",
		"tool":"devin","quantity":1,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}`
	handler := CreateEvent(service.NewEvents(duplicateStore{}), slog.Default())
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body)))

	if recorder.Code != http.StatusConflict {
		t.Fatalf("esperava 409, recebeu %d", recorder.Code)
	}
}

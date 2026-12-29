package handler

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ai-usage-tracker/api/internal/service"
)

func TestLoggingRecordsRejectedFields(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	create := CreateEvent(service.NewEvents(fakeStore{}), logger)
	body := `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123",
		"tool":"cursor","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}`

	Logging(logger, create).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body)),
	)

	for _, want := range []string{`"status":400`, `"field":"tool"`, `"field":"quantity"`} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("log sem %s: %s", want, output.String())
		}
	}
	// O valor enviado não vai para o log, só o motivo da recusa.
	if strings.Contains(output.String(), "cursor") {
		t.Errorf("log com o valor enviado: %s", output.String())
	}
}

func TestLoggingRecordsRequest(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	notFound := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	Logging(logger, notFound).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/nada", nil),
	)

	for _, want := range []string{`"method":"GET"`, `"path":"/nada"`, `"status":404`} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("log sem %s: %s", want, output.String())
		}
	}
}

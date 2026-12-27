package handler

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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

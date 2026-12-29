package handler

import (
	"log/slog"
	"net/http"
	"time"

	"ai-usage-tracker/api/internal/service"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
	errors []service.FieldError
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func Logging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(recorder, r)

		attrs := []any{
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration_ms", time.Since(start).Milliseconds(),
		}
		// Só o campo e o motivo: o valor enviado não vai para o log.
		if len(recorder.errors) > 0 {
			attrs = append(attrs, "errors", recorder.errors)
		}
		logger.Info("requisição", attrs...)
	})
}

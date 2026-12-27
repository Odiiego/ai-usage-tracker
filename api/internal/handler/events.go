package handler

import (
	"ai-usage-tracker/api/internal/domain"
	"ai-usage-tracker/api/internal/service"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"
)

const maxBodyBytes = 1 << 20

type errorResponse struct {
	Errors []service.FieldError `json:"errors"`
}

type eventResponse struct {
	EventID     string  `json:"event_id"`
	DeveloperID string  `json:"developer_id"`
	Tool        string  `json:"tool"`
	Quantity    float64 `json:"quantity"`
	CostUSD     float64 `json:"cost_usd"`
	Timestamp   string  `json:"timestamp"`
}

func CreateEvent(events *service.Events, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in service.EventInput
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		if err == nil {
			err = json.Unmarshal(body, &in)
		}
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Errors: []service.FieldError{{Field: "body", Message: "JSON inválido"}},
			})
			return
		}

		event, fieldErrs, err := events.Register(r.Context(), in)
		if errors.Is(err, domain.ErrDuplicateEvent) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "event_id já registrado"})
			return
		}
		if err != nil {
			logger.Error("registrar evento", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
			return
		}
		if len(fieldErrs) > 0 {
			writeJSON(w, http.StatusBadRequest, errorResponse{Errors: fieldErrs})
			return
		}

		writeJSON(w, http.StatusCreated, eventResponse{
			EventID:     event.ID,
			DeveloperID: event.DeveloperID,
			Tool:        string(event.Tool),
			Quantity:    event.Quantity,
			CostUSD:     float64(event.CostMicros) / 1_000_000,
			Timestamp:   event.Timestamp.Format(time.RFC3339Nano),
		})
	}
}

package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"ai-usage-tracker/api/internal/domain"
	"ai-usage-tracker/api/internal/service"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

type listItem struct {
	EventID   string  `json:"event_id"`
	Tool      string  `json:"tool"`
	Quantity  float64 `json:"quantity"`
	CostUSD   float64 `json:"cost_usd"`
	Timestamp string  `json:"timestamp"`
}

type listResponse struct {
	Items     []listItem `json:"items"`
	NextToken string     `json:"next_token,omitempty"`
}

func ListEvents(events *service.Events, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := defaultLimit
		if raw := r.URL.Query().Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 || parsed > maxLimit {
				writeJSON(w, http.StatusBadRequest, errorResponse{
					Errors: []service.FieldError{{Field: "limit", Message: "deve ser um número inteiro entre 1 e 100"}},
				})
				return
			}
			limit = parsed
		}

		id, ok := developerID(w, r)
		if !ok {
			return
		}
		token := r.URL.Query().Get("next_token")
		found, next, err := events.List(r.Context(), id, int32(limit), token)
		if errors.Is(err, domain.ErrInvalidToken) {
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Errors: []service.FieldError{{Field: "next_token", Message: "token inválido"}},
			})
			return
		}
		if err != nil {
			logger.Error("listar eventos", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
			return
		}
		// 404 só vale para a primeira página: depois dela o developer já existe.
		if len(found) == 0 && token == "" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "nenhum evento para este developer"})
			return
		}

		response := listResponse{Items: make([]listItem, 0, len(found)), NextToken: next}
		for _, e := range found {
			response.Items = append(response.Items, listItem{
				EventID:   e.ID,
				Tool:      string(e.Tool),
				Quantity:  e.Quantity,
				CostUSD:   float64(e.CostMicros) / 1_000_000,
				Timestamp: e.Timestamp.Format(time.RFC3339Nano),
			})
		}
		writeJSON(w, http.StatusOK, response)
	}
}

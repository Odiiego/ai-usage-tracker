package handler

import (
	"encoding/json"
	"net/http"

	"ai-usage-tracker/api/internal/service"
)

type errorResponse struct {
	Errors []service.FieldError `json:"errors"`
}

// writeBadRequest responde 400 e deixa os motivos para a linha de log da requisição.
func writeBadRequest(w http.ResponseWriter, errs ...service.FieldError) {
	if recorder, ok := w.(*statusRecorder); ok {
		recorder.errors = errs
	}
	writeJSON(w, http.StatusBadRequest, errorResponse{Errors: errs})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

package handler

import (
	"net/http"

	"ai-usage-tracker/api/internal/service"
)

// developerID lê o {id} da URL. Se for inválido, responde 400 e devolve false.
func developerID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if message := service.DeveloperIDError(id); message != "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Errors: []service.FieldError{{Field: "developer_id", Message: message}},
		})
		return "", false
	}
	return id, true
}

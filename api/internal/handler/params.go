package handler

import (
	"net/http"
	"unicode/utf8"

	"ai-usage-tracker/api/internal/service"
)

// developerID lê o {id} da URL. Se for longo demais, responde 400 e devolve false.
func developerID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if utf8.RuneCountInString(id) > service.MaxDeveloperIDLength {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Errors: []service.FieldError{{Field: "developer_id", Message: "deve ter no máximo 128 caracteres"}},
		})
		return "", false
	}
	return id, true
}

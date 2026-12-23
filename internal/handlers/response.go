package handlers

import (
	"encoding/json"
	"net/http"

	"api-doc-example/internal/models"
)

// writeJSON отправляет тело ответа в JSON с указанным HTTP-статусом.
func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// writeError отправляет ошибку в едином формате models.ErrorResponse.
// Код ошибки машинный (bad_request, not_found), сообщение — для человека.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, models.ErrorResponse{Error: code, Message: message})
}

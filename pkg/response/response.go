package response

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type Data map[string]any

type Response struct {
	Message string `json:"message"`
	Data    Data   `json:"data,omitempty"`
}

type ValidationErrorResponse struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Value   string `json:"value,omitempty"`
	Message string `json:"message"`
}

func writeHeaders(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
}

func JSON(w http.ResponseWriter, status int, data any) {
	writeHeaders(w, status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode json response", slog.Any("error", err))
	}
}

func Success(w http.ResponseWriter, status int, message string) {
	JSON(w, status, Response{Message: message})
}

func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, Response{Message: message})
}

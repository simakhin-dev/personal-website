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

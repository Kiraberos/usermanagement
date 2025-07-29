package response

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

type Handler struct {
	logger *slog.Logger
}

func New(logger *slog.Logger) *Handler {
	return &Handler{
		logger: logger,
	}
}

func (h *Handler) WithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		h.logger.ErrorContext(context.Background(), "Failed to marshal JSON response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if _, err := w.Write(response); err != nil {
		h.logger.ErrorContext(context.Background(), "Failed to write response", "error", err)
		return
	}
}

func (h *Handler) WithError(w http.ResponseWriter, code int, message string) {
	h.WithJSON(w, code, map[string]string{"error": message})
}

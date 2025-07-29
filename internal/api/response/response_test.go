package response

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func setupTest() (*Handler, *httptest.ResponseRecorder) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	handler := New(logger)
	recorder := httptest.NewRecorder()
	return handler, recorder
}

func TestWithJSON(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		handler, recorder := setupTest()
		payload := map[string]string{"message": "test"}

		handler.WithJSON(recorder, http.StatusOK, payload)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
		assert.JSONEq(t, `{"message":"test"}`, recorder.Body.String())
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		handler, recorder := setupTest()
		payload := make(chan int) // channels cannot be marshaled to JSON

		handler.WithJSON(recorder, http.StatusOK, payload)

		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestWithError(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		handler, recorder := setupTest()

		handler.WithError(recorder, http.StatusBadRequest, "test error")

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
		assert.JSONEq(t, `{"error":"test error"}`, recorder.Body.String())
	})
}

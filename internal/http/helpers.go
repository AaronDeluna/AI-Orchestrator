package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"ai-kanban/internal/http/dto"
	"ai-kanban/internal/model"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func decodeJSON(r *http.Request, dest any) error {
	return json.NewDecoder(r.Body).Decode(dest)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "INTERNAL_ERROR"
	message := "internal server error"

	switch {
	case errors.Is(err, model.ErrValidation), errors.Is(err, model.ErrInvalidStatus):
		status = http.StatusBadRequest
		code = "VALIDATION_ERROR"
		message = lastErrorMessage(err)
	case errors.Is(err, model.ErrUnauthorized):
		status = http.StatusUnauthorized
		code = "UNAUTHORIZED"
		message = lastErrorMessage(err)
	case errors.Is(err, model.ErrForbidden):
		status = http.StatusForbidden
		code = "FORBIDDEN"
		message = lastErrorMessage(err)
	case errors.Is(err, model.ErrNotFound):
		status = http.StatusNotFound
		code = "NOT_FOUND"
		message = lastErrorMessage(err)
	case errors.Is(err, model.ErrConflict):
		status = http.StatusConflict
		code = "CONFLICT"
		message = lastErrorMessage(err)
	}

	writeJSON(w, status, dto.ErrorResponse{
		Error: dto.ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

func lastErrorMessage(err error) string {
	parts := strings.Split(err.Error(), ": ")
	return parts[len(parts)-1]
}

package handler

import (
	"blog-api/internal/errors/apperrors"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"
)

type ErrorResponce struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func WriteError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	ErrorResponse := map[string]string{"error": message}
	json.NewEncoder(w).Encode(ErrorResponse)

	http.Error(w, message, statusCode)
}

func HandleServiceError(w http.ResponseWriter, err error) {

	var e validator.ValidationErrors
	switch {
	case errors.As(err, &e):
		WriteError(w, e.Error(), http.StatusBadRequest)
	default:
		switch {
		case errors.Is(err, apperrors.ErrUserAlreadyExists):
			WriteError(w, e.Error(), http.StatusConflict)
		case errors.Is(err, apperrors.ErrInvalidCredentials):
			WriteError(w, e.Error(), http.StatusUnauthorized)
		case errors.Is(err, apperrors.ErrPostNotFound):
			WriteError(w, e.Error(), http.StatusNotFound)
		case errors.Is(err, apperrors.ErrCommentNotFound):
			WriteError(w, e.Error(), http.StatusNotFound)
		case errors.Is(err, apperrors.ErrForbidden):
			WriteError(w, e.Error(), http.StatusForbidden)
		case errors.Is(err, apperrors.ErrUnauthorized):
			WriteError(w, e.Error(), http.StatusUnauthorized)
		default:
			WriteError(w, "Internal server error", http.StatusInternalServerError)
			log.Printf("Unhandled error: %v", err)
		}
	}
}

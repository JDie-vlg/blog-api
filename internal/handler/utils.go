package handler

import (
	"blog-api/internal/errors/apperrors"
	"encoding/json"
	"errors"
	"net/http"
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
}

func HandleServiceError(w http.ResponseWriter, err error) {

	switch {

	case errors.Is(err, apperrors.ErrPostNotFound):
		WriteError(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, apperrors.ErrUnauthorized):
		WriteError(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, apperrors.ErrUserAlreadyExists):
		WriteError(w, err.Error(), http.StatusConflict)
	case errors.Is(err, apperrors.ErrCommentNotFound):
		WriteError(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, apperrors.ErrForbidden):
		WriteError(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, apperrors.ErrInvalidCredentials):
		WriteError(w, err.Error(), http.StatusBadRequest)
	default:
		WriteError(w, err.Error(), http.StatusInternalServerError)
	}
}

//func HandleServiceError(w http.ResponseWriter, err error) {
//
//	var e validator.ValidationErrors
//	switch {
//	case errors.As(err, &e):
//		WriteError(w, e.Error(), http.StatusBadRequest)
//		return
//	default:
//		switch {
//		case errors.Is(err, apperrors.ErrUserAlreadyExists):
//			WriteError(w, err.Error(), http.StatusConflict)
//			return
//		case errors.Is(err, apperrors.ErrInvalidCredentials):
//			WriteError(w, err.Error(), http.StatusUnauthorized)
//			return
//		case errors.Is(err, apperrors.ErrPostNotFound):
//			WriteError(w, err.Error(), http.StatusNotFound)
//			return
//		case errors.Is(err, apperrors.ErrCommentNotFound):
//			WriteError(w, err.Error(), http.StatusNotFound)
//			return
//		case errors.Is(err, apperrors.ErrForbidden):
//			WriteError(w, err.Error(), http.StatusForbidden)
//			return
//		case errors.Is(err, apperrors.ErrUnauthorized):
//			WriteError(w, err.Error(), http.StatusUnauthorized)
//			return
//		default:
//			WriteError(w, "Internal server error", http.StatusInternalServerError)
//			log.Printf("Unhandled error: %v", err)
//			return
//		}
//	}
//}

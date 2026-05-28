package handler

import (
	"blog-api/internal/errors/apperrors"
	"blog-api/internal/middleware"
	"blog-api/internal/model"
	"blog-api/internal/service"
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

type AuthHandler struct {
	userService *service.UserService
}

func NewAuthHandler(userService *service.UserService) *AuthHandler {
	return &AuthHandler{
		userService: userService,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var UserCreateRequest model.UserCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&UserCreateRequest); err != nil {
		HandleServiceError(w, err)
		return
	}

	tokenResponse, errTokenResponse := h.userService.Register(r.Context(), &UserCreateRequest)
	if errTokenResponse != nil {
		switch errTokenResponse {
		case apperrors.ErrUserAlreadyExists:
			HandleServiceError(w, errTokenResponse)
			return
		default:
			HandleServiceError(w, errTokenResponse)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tokenResponse)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var UserLoginRequest model.UserLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&UserLoginRequest); err != nil {
		HandleServiceError(w, err)
		return
	}

	tokenResponse, errTokenResponse := h.userService.Login(r.Context(), &UserLoginRequest)

	if errTokenResponse != nil {
		switch {
		case errors.Is(errTokenResponse, apperrors.ErrUserNotFound):
			HandleServiceError(w, errTokenResponse)
			return
		case errors.Is(errTokenResponse, apperrors.ErrInvalidCredentials):
			HandleServiceError(w, errTokenResponse)
			return
		default:
			HandleServiceError(w, errTokenResponse)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(tokenResponse)
}

func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, ok := getUserIDFromContext(r.Context())
	if !ok {
		HandleServiceError(w, apperrors.ErrUserNotFound)
		return
	}

	user, errUser := h.userService.GetByID(r.Context(), id)
	if errUser != nil {
		switch errUser {
		case apperrors.ErrUserNotFound:
			HandleServiceError(w, errUser)
			return
		default:
			HandleServiceError(w, errUser)
			return
		}
	}

	userResponse := user.ToResponse()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(userResponse)
}

func writeError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	ErrorResponse := map[string]string{"error": message}
	json.NewEncoder(w).Encode(ErrorResponse)
}

func respondWithJSON(w http.ResponseWriter, code int, data interface{}) {
	response, _ := json.Marshal(data)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func getUserIDFromContext(ctx context.Context) (int, bool) {
	userID, ok := middleware.GetUserIDFromContext(ctx)
	if !ok {
		return 0, false
	}

	return userID, ok
}

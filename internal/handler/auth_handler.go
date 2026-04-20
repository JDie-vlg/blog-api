package handler

import (
	"blog-api/internal/middleware"
	"blog-api/internal/model"
	"blog-api/internal/service"
	"context"
	"encoding/json"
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

// Register обрабатывает запрос на регистрацию нового пользователя
// POST /api/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать обработку регистрации
	// Шаги:
	// 1. Проверить метод запроса (должен быть POST)
	// 2. Декодировать JSON тело в UserCreateRequest
	// 3. Вызвать userService.Register
	// 4. Обработать ошибки (ErrUserAlreadyExists -> 409 Conflict)
	// 5. Вернуть JSON ответ с токеном (201 Created)
	if r.Method != http.MethodPost {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var UserCreateRequest model.UserCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&UserCreateRequest); err != nil {
		writeError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	tokenResponse, errTokenResponse := h.userService.Register(r.Context(), &UserCreateRequest)
	if errTokenResponse != nil {
		switch errTokenResponse {
		case service.ErrUserAlreadyExists:
			writeError(w, "User already exists", http.StatusConflict)
			return
		default:
			writeError(w, errTokenResponse.Error(), http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tokenResponse)
}

// Login обрабатывает запрос на вход пользователя
// POST /api/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать обработку входа
	// Шаги:
	// 1. Проверить метод запроса (должен быть POST)
	// 2. Декодировать JSON тело в UserLoginRequest
	// 3. Вызвать userService.Login
	// 4. Обработать ошибки (ErrInvalidCredentials -> 401 Unauthorized)
	// 5. Вернуть JSON ответ с токеном (200 OK)

	if r.Method != http.MethodPost {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var UserLoginRequest model.UserLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&UserLoginRequest); err != nil {
		writeError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	tokenResponse, errTokenResponse := h.userService.Login(r.Context(), &UserLoginRequest)

	if errTokenResponse != nil {
		switch errTokenResponse {
		case service.ErrUserNotFound:
			writeError(w, "User not found", http.StatusNotFound)
			return
		case service.ErrInvalidCredentials:
			writeError(w, errTokenResponse.Error(), http.StatusUnauthorized)
			return
		default:
			writeError(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(tokenResponse)
}

// GetProfile возвращает профиль текущего пользователя (опционально)
// Этот метод не используется в эталонной реализации
func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// TODO: Опционально - реализовать получение профиля
	// Этот эндпоинт не обязателен для базовой реализации

	if r.Method != http.MethodGet {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	id, ok := getUserIDFromContext(r.Context())
	if !ok {
		writeError(w, "User not found in context", http.StatusNotFound)
	}

	user, errUser := h.userService.GetByID(r.Context(), id)
	if errUser != nil {
		switch errUser {
		case service.ErrUserNotFound:
			writeError(w, "User not found", http.StatusNotFound)
			return
		default:
			writeError(w, "Internal server error", http.StatusInternalServerError)
		}
	}

	userResponse := user.ToResponse()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(userResponse)
}

// writeError отправляет JSON ответ с ошибкой
func writeError(w http.ResponseWriter, message string, statusCode int) {
	// TODO: Реализовать отправку ошибки в формате JSON
	// Создать структуру ErrorResponse и отправить как JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	ErrorResponse := map[string]string{"error": message}
	json.NewEncoder(w).Encode(ErrorResponse)

	http.Error(w, message, statusCode)
}

func respondWithJSON(w http.ResponseWriter, code int, data interface{}) {
	response, _ := json.Marshal(data)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// getUserIDFromContext извлекает ID пользователя из контекста
func getUserIDFromContext(ctx context.Context) (int, bool) {
	// TODO: Извлечь userID из контекста
	// Ключ устанавливается в auth middleware
	userID, ok := middleware.GetUserIDFromContext(ctx)
	if !ok {
		return 0, false
	}

	return userID, ok
}

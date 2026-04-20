package middleware

import (
	"blog-api/pkg/auth"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const (
	// UserIDKey is the key for storing user ID in context
	UserIDKey contextKey = "userID"
	// UserEmailKey is the key for storing user email in context
	UserEmailKey contextKey = "userEmail"
	// UserNameKey is the key for storing username in context
	UserNameKey contextKey = "username"
)

// AuthMiddleware provides JWT authentication
type AuthMiddleware struct {
	jwtManager *auth.JWTManager
}

// NewAuthMiddleware creates a new auth middleware instance
func NewAuthMiddleware(jwtManager *auth.JWTManager) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
	}
}

// RequireAuth is a middleware that requires valid JWT token
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: Реализовать проверку JWT токена
		// Шаги:
		// 1. Извлечь токен из заголовка Authorization (Bearer токен)
		// 2. Валидировать токен через jwtManager
		// 3. Обработать ошибки валидации (истек, невалидный и т.д.)
		// 4. Добавить данные пользователя в контекст (UserIDKey, UserEmailKey, UserNameKey)
		// 5. Передать управление следующему handler

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		parts := strings.TrimPrefix(authHeader, "Bearer ")
		if len(parts) <= 2 {
			http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
			return
		}
		tokenStr := strings.TrimSpace(authHeader[len("Bearer "):])
		claims, err := m.jwtManager.ValidateToken(tokenStr)

		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
		}

		ctx := context.WithValue(r.Context(), UserEmailKey, claims.Email)
		ctx = context.WithValue(ctx, UserNameKey, claims.Username)
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// OptionalAuth is a middleware that extracts JWT token if present, but doesn't require it
func (m *AuthMiddleware) OptionalAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Реализовать опциональную проверку JWT токена
		// Шаги:
		// 1. Попытаться извлечь токен из заголовка
		// 2. Если токен есть - валидировать его
		// 3. Если токен валидный - добавить данные в контекст
		// 4. Если токена нет или он невалидный - продолжить как анонимный
		// 5. В любом случае передать управление следующему handler

		token, err := extractToken(r)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		claim, err := m.jwtManager.ValidateToken(token)
		if err == nil {
			ctx := context.WithValue(r.Context(), UserEmailKey, claim.Email)
			ctx = context.WithValue(ctx, UserNameKey, claim.Username)
			ctx = context.WithValue(ctx, UserIDKey, claim.UserID)
			r = r.WithContext(ctx)
		} else {
			log.Println(err)
		}
		next.ServeHTTP(w, r)
	}
}

// extractToken извлекает JWT токен из заголовка Authorization
func extractToken(r *http.Request) (string, error) {
	// TODO: Извлечь JWT токен из заголовка Authorization
	// Формат: "Bearer <token>"

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("Authorization header required")
	}

	const bearerPrefix = "Bearer "
	if !strings.HasPrefix(authHeader, bearerPrefix) {
		return "", fmt.Errorf("Invalid authorization format")
	}

	tokenStr := strings.TrimSpace(authHeader[len(bearerPrefix):])
	if tokenStr == "" {
		return "", fmt.Errorf("empty token")
	}

	return tokenStr, nil
}

// GetUserIDFromContext извлекает ID пользователя из контекста
func GetUserIDFromContext(ctx context.Context) (int, bool) {
	// TODO: Извлечь userID из контекста (ключ UserIDKey)
	userID, ok := ctx.Value(UserIDKey).(int)
	log.Printf("UserID %d\n", userID)
	return userID, ok
}

// GetUserEmailFromContext извлекает email пользователя из контекста
func GetUserEmailFromContext(ctx context.Context) (string, bool) {
	// TODO: Извлечь email из контекста (ключ UserEmailKey)
	email, ok := ctx.Value(UserEmailKey).(string)
	log.Printf("UserEmail %s\n", email)
	return email, ok
}

// GetUsernameFromContext извлекает username из контекста
func GetUsernameFromContext(ctx context.Context) (string, bool) {
	// TODO: Извлечь username из контекста (ключ UserNameKey)
	username, ok := ctx.Value(UserNameKey).(string)
	log.Printf("UserName %s\n", username)
	return username, ok
}

// writeJSONError отправляет ошибку в формате JSON
func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	// TODO: Отправить ошибку в формате JSON
	// Создать структуру ErrorResponse и отправить как JSON
	w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)

	json.NewEncoder(w).Encode(map[string]string{
		"error":   "unauthorized",
		"message": message,
	})
}

// Вспомогательные функции для упрощения использования middleware

// Chain позволяет объединить несколько middleware в цепочку
func Chain(handler http.HandlerFunc, middlewares ...func(http.HandlerFunc) http.HandlerFunc) http.HandlerFunc {
	// TODO: Реализовать объединение middleware в цепочку
	// Применить их в правильном порядке
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

package handler

import (
	"blog-api/internal/model"
	"blog-api/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type PostHandler struct {
	postService *service.PostService
}

func NewPostHandler(postService *service.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

// Create обрабатывает создание нового поста
// POST /api/posts
// Требует аутентификации
func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать создание поста
	// Шаги:
	// 1. Проверить метод запроса (должен быть POST)
	// 2. Получить userID из контекста (установлен middleware)
	// 3. Декодировать JSON тело в PostCreateRequest
	// 4. Создать пост через postService.Create
	// 5. Вернуть созданный пост как JSON (201 Created)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	defer r.Body.Close()

	var PostCreateRequest model.PostCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&PostCreateRequest); err != nil {
		writeError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	post, errPost := h.postService.Create(r.Context(), userID, &PostCreateRequest)
	if errPost != nil {
		switch errPost {
		case service.ErrPostNotFound:
			writeError(w, "Post not found", http.StatusNotFound)
		default:
			writeError(w, "Failed to create post", http.StatusInternalServerError)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
}

// GetByID возвращает пост по ID
// GET /api/posts/{id}
// Не требует аутентификации
func (h *PostHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать получение поста по ID
	// Шаги:
	// 1. Проверить метод запроса (должен быть GET)
	// 2. Извлечь ID из URL пути
	// 3. Получить пост через postService.GetByID
	// 4. Обработать ошибки (ErrPostNotFound -> 404)
	// 5. Вернуть пост как JSON (200 OK)

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	postIDstr := extractIDFromPath(r.URL.Path, "/api/posts/")
	postID, err := strconv.Atoi(postIDstr)
	if err != nil {
		writeError(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, errPost := h.postService.GetByID(r.Context(), postID)
	if errPost != nil {
		switch errPost {
		case service.ErrPostNotFound:
			writeError(w, "Post not found", http.StatusNotFound)
		default:
			writeError(w, "Failed to get post", http.StatusInternalServerError)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(post)
}

// GetAll возвращает список постов с пагинацией
// GET /api/posts?limit=10&offset=0
// Не требует аутентификации
func (h *PostHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать получение списка постов
	// Шаги:
	// 1. Проверить метод запроса (должен быть GET)
	// 2. Извлечь параметры пагинации из query string
	// 3. Получить посты через postService.GetAll
	// 4. Создать ответ с метаданными пагинации
	// 5. Вернуть список постов как JSON (200 OK)
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	searchStr := strings.TrimSpace(r.URL.Query().Get("search"))

	limit := 10
	if limitStr != "" {
		parsLimit, err := strconv.Atoi(limitStr)
		if err == nil {
			limit = parsLimit
		}
	}

	offset := 0
	if offsetStr != "" {
		parsOffset, err := strconv.Atoi(offsetStr)
		if err == nil {
			offset = parsOffset
		}
	}

	var (
		posts       []*model.Post
		countPosts  int
		errGetPosts error
	)

	if searchStr == "" {
		posts, countPosts, errGetPosts = h.postService.GetAll(r.Context(), limit, offset)
	}

	if errGetPosts != nil {
		switch errGetPosts {
		case service.ErrPostNotFound:
			writeError(w, "Post not found", http.StatusNotFound)
			return
		default:
			writeError(w, "Failed to get posts", http.StatusInternalServerError)
			return
		}
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"posts":       posts,
		"total":       countPosts,
		"limit":       limit,
		"offset":      offset,
		"page":        (offset / limit) + 1,
		"total_pages": (countPosts + limit - 1) / limit,
	})
}

// Update обновляет пост
// PUT /api/posts/{id}
// Требует аутентификации, может обновить только автор
func (h *PostHandler) Update(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать обновление поста
	// Шаги:
	// 1. Проверить метод запроса (должен быть PUT)
	// 2. Получить userID из контекста
	// 3. Извлечь ID поста из URL
	// 4. Декодировать JSON тело в PostUpdateRequest
	// 5. Обновить через postService.Update
	// 6. Обработать ошибки (404 для не найден, 403 для чужого поста)
	// 7. Вернуть обновленный пост как JSON (200 OK)

	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := extractIDFromPath(r.URL.Path, "/api/posts/")
	postID, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	var PostUpdateRequest model.PostUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&PostUpdateRequest); err != nil {
		writeError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	post, errPost := h.postService.Update(r.Context(), postID, userID, &PostUpdateRequest)
	if errPost != nil {
		switch errPost {
		case service.ErrPostNotFound:
			writeError(w, "Post not found", http.StatusNotFound)
			return
		default:
			writeError(w, "Failed to update post", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(post)
}

// Delete удаляет пост
// DELETE /api/posts/{id}
// Требует аутентификации, может удалить только автор
func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать удаление поста
	// Шаги:
	// 1. Проверить метод запроса (должен быть DELETE)
	// 2. Получить userID из контекста
	// 3. Извлечь ID поста из URL
	// 4. Удалить через postService.Delete
	// 5. Обработать ошибки (404 для не найден, 403 для чужого поста)
	// 6. Вернуть 204 No Content при успехе
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	}
	postIDStr := extractIDFromPath(r.URL.Path, "/api/posts/")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		writeError(w, "Invalid post ID", http.StatusBadRequest)
	}
	errDelete := h.postService.Delete(r.Context(), postID, userID)
	if errDelete != nil {
		switch errDelete {
		case service.ErrPostNotFound:
			writeError(w, "Post not found", http.StatusNotFound)
			return
		default:
			writeError(w, "Failed to delete post", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(postID)

}

// GetByAuthor возвращает посты конкретного автора
// GET /api/posts/author/{authorID}?limit=10&offset=0
// Не требует аутентификации
func (h *PostHandler) GetByAuthor(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать получение постов автора
	// Шаги:
	// 1. Проверить метод запроса (должен быть GET)
	// 2. Извлечь ID автора из URL
	// 3. Извлечь параметры пагинации из query string
	// 4. Получить посты через postService.GetByAuthor
	// 5. Создать ответ с метаданными и списком постов
	// 6. Вернуть как JSON (200 OK)
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	authorIDStr := extractIDFromPath(r.URL.Path, "/api/authors/")
	authorID, err := strconv.Atoi(authorIDStr)
	if err != nil {
		writeError(w, "Invalid author ID", http.StatusBadRequest)
	}

	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10
	if limitStr != "" {
		parsLimit, err := strconv.Atoi(limitStr)
		if err == nil {
			limit = parsLimit
		}
	}

	offset := 0
	if offsetStr != "" {
		parsOffset, err := strconv.Atoi(offsetStr)
		if err == nil {
			offset = parsOffset
		}
	}

	posts, countPosts, errGetPosts := h.postService.GetByAuthor(r.Context(), authorID, limit, offset)
	if errGetPosts != nil {
		switch errGetPosts {
		case service.ErrPostNotFound:
			writeError(w, "Post not found", http.StatusNotFound)
			return
		default:
			writeError(w, "Failed to get posts", http.StatusInternalServerError)
			return
		}
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"posts":       posts,
		"count_posts": countPosts,
		"limit":       limit,
		"offset":      offset,
		"page":        (offset / limit) + 1,
		"total_pages": (countPosts + limit - 1) / limit,
	})
}

// extractIDFromPath извлекает ID из пути URL
func extractIDFromPath(path, prefix string) string {
	// TODO: Реализовать извлечение ID из пути
	// Пример: path = "/api/posts/123", prefix = "/api/posts/"
	// Должен вернуть "123"
	id := strings.Split(strings.TrimPrefix(path, prefix), "/")

	return id[0]
}

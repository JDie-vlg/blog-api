package handler

import (
	"blog-api/internal/errors/apperrors"
	"blog-api/internal/logger"
	"blog-api/internal/model"
	"blog-api/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type PostHandler struct {
	postService *service.PostService
}

//var eventLogger = logger.NewEventLogger("log.txt")

func NewPostHandler(postService *service.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {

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
		HandleServiceError(w, err)
		return
	}

	post, errPost := h.postService.Create(r.Context(), userID, &PostCreateRequest)
	if errPost != nil {
		switch errPost {
		case apperrors.ErrPostNotFound:
			HandleServiceError(w, errPost)
			return
		default:
			HandleServiceError(w, errPost)
			return
		}
	}

	logText := fmt.Sprintf("User %d create post %d", userID, post.ID)
	logger.EventLoggers.LogEvent(logText)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) GetByID(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postIDstr := extractIDFromPath(r.URL.Path, "/api/posts/")
	postID, err := strconv.Atoi(postIDstr)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	post, errPost := h.postService.GetByID(r.Context(), postID)
	if errPost != nil {
		HandleServiceError(w, errPost)
		return
		//switch errPost {
		//case service.ErrPostNotFound:
		//	HandleServiceError(w, errPost)
		//	return
		//	default:
		//		HandleServiceError(w, errPost)
		//		return
		//}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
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
		case apperrors.ErrPostNotFound:
			HandleServiceError(w, errGetPosts)
			return
		default:
			HandleServiceError(w, errGetPosts)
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

func (h *PostHandler) Update(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := extractIDFromPath(r.URL.Path, "/api/posts/")
	postID, err := strconv.Atoi(idStr)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	var PostUpdateRequest model.PostUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&PostUpdateRequest); err != nil {
		HandleServiceError(w, err)
		return
	}

	post, errPost := h.postService.Update(r.Context(), postID, userID, &PostUpdateRequest)
	if errPost != nil {
		switch errPost {
		case apperrors.ErrPostNotFound:
			HandleServiceError(w, errPost)
			return
		default:
			HandleServiceError(w, errPost)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	postIDStr := extractIDFromPath(r.URL.Path, "/api/posts/")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		writeError(w, "Invalid post ID", http.StatusBadRequest)
	}
	errDelete := h.postService.Delete(r.Context(), postID, userID)
	if errDelete != nil {
		switch errDelete {
		case apperrors.ErrPostNotFound:
			HandleServiceError(w, errDelete)
			return
		default:
			HandleServiceError(w, errDelete)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(postID)

}

func (h *PostHandler) GetByAuthor(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	authorIDStr := extractIDFromPath(r.URL.Path, "/api/authors/")
	authorID, err := strconv.Atoi(authorIDStr)
	if err != nil {
		HandleServiceError(w, err)
		return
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
		case apperrors.ErrPostNotFound:
			HandleServiceError(w, errGetPosts)
			return
		default:
			HandleServiceError(w, errGetPosts)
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

func extractIDFromPath(path, prefix string) string {

	id := strings.Split(strings.TrimPrefix(path, prefix), "/")

	return id[0]
}

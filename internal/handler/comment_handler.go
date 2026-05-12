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

type CommentHandler struct {
	commentService *service.CommentService
}

func NewCommentHandler(commentService *service.CommentService) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
	}
}

func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		HandleServiceError(w, apperrors.ErrUserNotFound)
		return
	}

	path := r.URL.Path
	idStr := extractPostIDFromCommentsPath(path, "/api/posts/")
	postID, err := strconv.Atoi(idStr)
	if err != nil {
		//writeError(w, "Invalid post_id", http.StatusBadRequest)
		HandleServiceError(w, err)
	}

	var req model.CommentCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleServiceError(w, err)
		return
	}

	comment, err := h.commentService.Create(r.Context(), userID, postID, &req)
	if err != nil {
		switch err {
		case service.ErrPostNotExists:
			HandleServiceError(w, err)
		default:
			HandleServiceError(w, err)
		}
		return
	}

	eventLogger := logger.NewEventLogger("log.txt")

	eventLogger.Start()

	logText := fmt.Sprintf("User %d create comment %d", userID, comment.ID)

	eventLogger.LogEvent(logText)
	eventLogger.Stop()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(comment)
}

func (h *CommentHandler) GetByID(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := extractIDFromPath(r.URL.Path, "/api/comments/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	comment, err := h.commentService.GetByID(r.Context(), id)
	if err != nil {
		if err == service.ErrCommentNotFound {
			HandleServiceError(w, err)
		} else {
			HandleServiceError(w, err)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(comment)

}

func (h *CommentHandler) GetByPost(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать получение комментариев к посту

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path

	idStr := extractPostIDFromCommentsPath(path, "/api/posts/")
	postID, err := strconv.Atoi(idStr)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit <= 0 {
		limit = 20
	}
	offset, _ := strconv.Atoi(query.Get("offset"))
	if offset < 0 {
		offset = 0
	}

	comments, total, errGetComments := h.commentService.GetByPost(r.Context(), postID, limit, offset)
	if errGetComments != nil {
		if errGetComments == service.ErrPostNotExists {
			HandleServiceError(w, errGetComments)
		} else {
			HandleServiceError(w, errGetComments)
		}
		return
	}

	type CommentsResponse struct {
		Comments []*model.Comment `json:"comments"`
		Total    int              `json:"total"`
		Limit    int              `json:"limit"`
		Offset   int              `json:"offset"`
		PostID   int              `json:"post_id"`
	}

	resp := CommentsResponse{
		Comments: comments,
		Total:    total,
		Limit:    limit,
		Offset:   offset,
		PostID:   postID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func (h *CommentHandler) Update(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		HandleServiceError(w, apperrors.ErrUserNotFound)
		return
	}

	idStr := extractIDFromPath(r.URL.Path, "/api/comments/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	var req model.CommentUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleServiceError(w, err)
		return
	}

	comment, err := h.commentService.Update(r.Context(), id, userID, &req)
	if err != nil {
		switch err {
		case service.ErrCommentNotFound:
			HandleServiceError(w, err)
		case service.ErrForbidden:
			HandleServiceError(w, err)
		default:
			HandleServiceError(w, err)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(comment)
}

func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		HandleServiceError(w, apperrors.ErrUnauthorized)
		return
	}

	idStr := extractIDFromPath(r.URL.Path, "/api/comments/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, "Invalid comment ID", http.StatusBadRequest)
		return
	}

	errDelete := h.commentService.Delete(r.Context(), id, userID)
	if errDelete != nil {
		switch errDelete {
		case service.ErrCommentNotFound:
			HandleServiceError(w, errDelete)
		default:
			HandleServiceError(w, errDelete)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(id)
}

func extractPostIDFromCommentsPath(path, prefix string) string {
	postID := strings.Split(strings.TrimPrefix(path, prefix), "/")
	if len(postID) == 0 {
		return ""
	}

	return postID[0]
}

package service

import (
	"blog-api/internal/model"
	"context"
)

type CommentServiceInterface interface {
	Create(ctx context.Context, userID, postID int, content string) (*model.Comment, error)
	GetByPost(ctx context.Context, postID, limit, offset int) ([]*model.Comment, int, error)
}

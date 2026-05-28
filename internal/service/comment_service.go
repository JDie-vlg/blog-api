package service

import (
	"blog-api/internal/errors/apperrors"
	"blog-api/internal/model"
	"blog-api/internal/repository"
	"context"
	"fmt"
)

//var (
//	ErrCommentNotFound = errors.New("Comment not found")
//)

type CommentService struct {
	commentRepo repository.CommentRepository
	postRepo    repository.PostRepository
	userRepo    repository.UserRepository
}

func NewCommentService(
	commentRepo repository.CommentRepository,
	postRepo repository.PostRepository,
	userRepo repository.UserRepository,
) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		postRepo:    postRepo,
		userRepo:    userRepo,
	}
}

func (s *CommentService) Create(ctx context.Context, userID, postID int, req *model.CommentCreateRequest) (*model.Comment, error) {

	errValidate := validateCommentCreateRequest(req)
	if errValidate != nil {
		return nil, fmt.Errorf("validate comment create request: %w", errValidate)
	}

	existsPost, errExistsPost := s.postRepo.Exists(ctx, postID)
	if errExistsPost != nil {
		return nil, fmt.Errorf("post exists: %w", errExistsPost)
	}
	if !existsPost {
		return nil, apperrors.ErrPostNotFound
	}

	comment := &model.Comment{
		Content:  req.Content,
		PostID:   postID,
		AuthorID: userID,
	}

	//EventLog := logger.NewEventLogger("log.txt")
	//EventLog.LogEvent(comment.Content)

	errCreate := s.commentRepo.Create(ctx, comment)
	if errCreate != nil {
		return nil, fmt.Errorf("comment service error: %w", errCreate)
	}

	return comment, nil
}

func (s *CommentService) GetByID(ctx context.Context, id int) (*model.Comment, error) {

	comment, err := s.commentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.ErrCommentNotFound
	}

	return comment, nil
}

func (s *CommentService) GetByPost(ctx context.Context, postID int, limit, offset int) ([]*model.Comment, int, error) {

	if limit < 1 || limit > 100 {
		return nil, 0, fmt.Errorf("limit cannot be less than 1 and greater than 100: %d", limit)
	}

	if offset < 0 {
		return nil, 0, apperrors.ErrCommentNotFound
	}

	existsPost, errExistsPost := s.postRepo.Exists(ctx, postID)
	if errExistsPost != nil {
		return nil, 0, fmt.Errorf("post exists: %w", errExistsPost)
	}
	if !existsPost {
		return nil, 0, apperrors.ErrPostNotFound
	}

	comments, errComment := s.commentRepo.GetByPostID(ctx, postID, limit, offset)
	if errComment != nil {
		return nil, 0, fmt.Errorf("comment service error: %w", errComment)
	}

	commentsCount, errCounts := s.commentRepo.GetCountByPostID(ctx, postID)
	if errCounts != nil {
		return nil, 0, fmt.Errorf("comment service error: %w", errCounts)
	}

	return comments, commentsCount, nil
}

func (s *CommentService) Update(ctx context.Context, id int, userID int, req *model.CommentUpdateRequest) (*model.Comment, error) {
	if err := validateCommentUpdateRequest(req); err != nil {
		return nil, fmt.Errorf("validate comment update request error: %w", err)
	}

	existsComment, errExists := s.commentRepo.Exists(ctx, id)
	if errExists != nil {
		return nil, fmt.Errorf("comment service error: %w", errExists)
	}
	if !existsComment {
		return nil, apperrors.ErrCommentNotFound
	}

	comment, errComment := s.commentRepo.GetByID(ctx, id)
	if errComment != nil {
		return nil, fmt.Errorf("comment service error: %w", errComment)
	}

	if userID != comment.AuthorID {
		return nil, apperrors.ErrUnauthorized
	}

	comment.Content = req.Content
	errUpdate := s.commentRepo.Update(ctx, comment)
	if errUpdate != nil {
		return nil, fmt.Errorf("comment service error: %w", errUpdate)
	}

	return comment, nil
}

func (s *CommentService) Delete(ctx context.Context, id int, userID int) error {

	commentExists, errExists := s.commentRepo.Exists(ctx, id)
	if errExists != nil {
		return apperrors.ErrCommentNotFound
	}
	if !commentExists {
		return apperrors.ErrCommentNotFound
	}

	comment, errComment := s.commentRepo.GetByID(ctx, id)
	if errComment != nil {
		return fmt.Errorf("comment service error: %w", errComment)
	}

	if userID != comment.AuthorID {
		return apperrors.ErrUnauthorized
	}

	errDelete := s.commentRepo.Delete(ctx, id)
	if errDelete != nil {
		return fmt.Errorf("comment service error: %w", errDelete)
	}

	return nil
}

func (s *CommentService) GetByAuthor(ctx context.Context, authorID int, limit, offset int) ([]*model.Comment, int, error) {

	if limit < 1 || limit > 100 {
		return nil, 0, fmt.Errorf("limit cannot be less than 1 and greater than 100: %d", limit)
	}

	if offset < 0 {
		return nil, 0, apperrors.ErrCommentNotFound
	}

	comments, errComments := s.commentRepo.GetByAuthorID(ctx, authorID, limit, offset)
	if errComments != nil {
		return nil, 0, fmt.Errorf("comment service error: %w", errComments)
	}

	commentsCountAuthor, errCountsAuthor := s.commentRepo.GetCountByAuthorID(ctx, authorID)
	if errCountsAuthor != nil {
		return nil, 0, fmt.Errorf("comment service error: %w", errCountsAuthor)
	}

	return comments, commentsCountAuthor, nil
}

func validateCommentCreateRequest(req *model.CommentCreateRequest) error {

	if req.Content == "" {
		return fmt.Errorf("content cannot be empty")
	}

	if len(req.Content) > 1000 {
		return fmt.Errorf("content cannot exceed 1000 characters")
	}

	if len(req.Content) < 1 {
		return fmt.Errorf("content must be at least 1 character")
	}

	return nil
}

func validateCommentUpdateRequest(req *model.CommentUpdateRequest) error {
	if req.Content == "" {
		return fmt.Errorf("content cannot be empty")
	}

	if len(req.Content) > 1000 {
		return fmt.Errorf("content cannot exceed 1000 characters")
	}

	if len(req.Content) < 1 {
		return fmt.Errorf("content must be at least 1 character")
	}

	return nil
}

package service

import (
	"blog-api/internal/model"
	"blog-api/internal/repository"
	"context"
	"errors"
	"fmt"
)

var (
	ErrCommentNotFound = errors.New("comment not found")
	ErrPostNotExists   = errors.New("post does not exist")
)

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
	// TODO: Создать новый комментарий
	// Шаги:
	// 1. Валидация данных (content не пустой и <= 1000 символов)
	// 2. Проверить что пост существует
	// 3. Создать модель комментария с userID как автором
	// 4. Сохранить через репозиторий
	// 5. Опционально: обогатить ответ информацией об авторе
	// 6. Вернуть созданный комментарий

	errValidate := validateCommentCreateRequest(req)
	if errValidate != nil {
		return nil, fmt.Errorf("validate comment create request: %w", errValidate)
	}

	existsPost, errExistsPost := s.postRepo.Exists(ctx, postID)
	if errExistsPost != nil {
		return nil, fmt.Errorf("post exists: %w", errExistsPost)
	}
	if !existsPost {
		return nil, ErrPostNotExists
	}

	comment := &model.Comment{
		Content:  req.Content,
		PostID:   postID,
		AuthorID: userID,
	}

	errCreate := s.commentRepo.Create(ctx, comment)
	if errCreate != nil {
		return nil, fmt.Errorf("comment service error: %w", errCreate)
	}

	return comment, nil
}

func (s *CommentService) GetByID(ctx context.Context, id int) (*model.Comment, error) {
	// TODO: Получить комментарий по ID
	// Шаги:
	// 1. Получить комментарий через репозиторий
	// 2. Опционально: добавить информацию об авторе
	// 3. Вернуть результат или ErrCommentNotFound

	comment, err := s.commentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrCommentNotFound
	}

	return comment, nil
}

func (s *CommentService) GetByPost(ctx context.Context, postID int, limit, offset int) ([]*model.Comment, int, error) {
	// TODO: Получить комментарии к посту с пагинацией
	// Шаги:
	// 1. Валидировать параметры пагинации (limit по умолчанию 20, максимум 100)
	// 2. Опционально: проверить существование поста
	// 3. Получить комментарии через репозиторий
	// 4. Получить общее количество для пагинации
	// 5. Опционально: обогатить данные информацией об авторах
	// 6. Вернуть комментарии и общее количество

	if limit < 1 || limit > 100 {
		return nil, 0, fmt.Errorf("limit cannot be less than 1 and greater than 100: %d", limit)
	}

	if offset < 0 {
		return nil, 0, ErrCommentNotFound
	}

	existsPost, errExistsPost := s.postRepo.Exists(ctx, postID)
	if errExistsPost != nil {
		return nil, 0, fmt.Errorf("post exists: %w", errExistsPost)
	}
	if !existsPost {
		return nil, 0, ErrPostNotExists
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
	// TODO: Обновить комментарий
	// Шаги:
	// 1. Найти существующий комментарий
	// 2. Проверить что userID является автором (иначе ErrForbidden)
	// 3. Валидировать новый content
	// 4. Обновить content и временную метку
	// 5. Сохранить через репозиторий
	// 6. Опционально: добавить информацию об авторе
	// 7. Вернуть обновленный комментарий
	if err := validateCommentUpdateRequest(req); err != nil {
		return nil, fmt.Errorf("validate comment update request error: %w", err)
	}

	existsComment, errExists := s.commentRepo.Exists(ctx, id)
	if errExists != nil {
		return nil, fmt.Errorf("comment service error: %w", errExists)
	}
	if !existsComment {
		return nil, ErrCommentNotFound
	}

	comment, errComment := s.commentRepo.GetByID(ctx, id)
	if errComment != nil {
		return nil, fmt.Errorf("comment service error: %w", errComment)
	}

	if userID != comment.AuthorID {
		return nil, ErrUnauthorized
	}

	comment.Content = req.Content
	errUpdate := s.commentRepo.Update(ctx, comment)
	if errUpdate != nil {
		return nil, fmt.Errorf("comment service error: %w", errUpdate)
	}

	return comment, nil
}

func (s *CommentService) Delete(ctx context.Context, id int, userID int) error {
	// TODO: Удалить комментарий
	// Шаги:
	// 1. Найти комментарий и проверить существование
	// 2. Проверить что userID является автором
	// 3. Удалить через репозиторий
	// 4. Вернуть соответствующую ошибку при неудаче

	commentExists, errExists := s.commentRepo.Exists(ctx, id)
	if errExists != nil {
		return ErrCommentNotFound
	}
	if !commentExists {
		return ErrCommentNotFound
	}

	comment, errComment := s.commentRepo.GetByID(ctx, id)
	if errComment != nil {
		return fmt.Errorf("comment service error: %w", errComment)
	}

	if userID != comment.AuthorID {
		return ErrUnauthorized
	}

	errDelete := s.commentRepo.Delete(ctx, id)
	if errDelete != nil {
		return fmt.Errorf("comment service error: %w", errDelete)
	}

	return nil
}

func (s *CommentService) GetByAuthor(ctx context.Context, authorID int, limit, offset int) ([]*model.Comment, int, error) {
	// TODO: Получить комментарии конкретного автора
	// Шаги:
	// 1. Валидировать параметры пагинации
	// 2. Получить комментарии автора через репозиторий
	// 3. Получить общее количество комментариев автора
	// 4. Опционально: добавить информацию об авторе
	// 5. Вернуть результат с общим количеством

	if limit < 1 || limit > 100 {
		return nil, 0, fmt.Errorf("limit cannot be less than 1 and greater than 100: %d", limit)
	}

	if offset < 0 {
		return nil, 0, ErrCommentNotFound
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

// validateCommentCreateRequest проверяет корректность данных для создания комментария
func validateCommentCreateRequest(req *model.CommentCreateRequest) error {
	// TODO: Реализовать валидацию content и PostID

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

// validateCommentUpdateRequest проверяет корректность данных для обновления комментария
func validateCommentUpdateRequest(req *model.CommentUpdateRequest) error {
	// TODO: Реализовать валидацию content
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

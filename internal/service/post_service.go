package service

import (
	"blog-api/internal/model"
	"blog-api/internal/repository"
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrPostNotFound = errors.New("Post not found")
	ErrUnauthorized = errors.New("Unauthorized")
	ErrForbidden    = errors.New("Forbidden")
)

type PostService struct {
	postRepo repository.PostRepository
	userRepo repository.UserRepository
}

func NewPostService(postRepo repository.PostRepository, userRepo repository.UserRepository) *PostService {
	return &PostService{
		postRepo: postRepo,
		userRepo: userRepo,
	}
}

func (s *PostService) Create(ctx context.Context, userID int, req *model.PostCreateRequest) (*model.Post, error) {
	// TODO: Создать новый пост
	// Шаги:
	// 1. Валидация данных (title не пустой и <= 200 символов, content не пустой)
	// 2. Создать модель поста с данными из запроса и userID
	// 3. Сохранить через репозиторий
	// 4. Вернуть созданный пост

	err := validatePostCreateRequest(req)
	if err != nil {
		return nil, fmt.Errorf("validation error: %s", err)
	}

	post := &model.Post{
		Title:     req.Title,
		Content:   req.Content,
		AuthorID:  userID,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	errCreate := s.postRepo.Create(ctx, post)
	if errCreate != nil {
		return nil, fmt.Errorf("error creating post: %s", errCreate)
	}

	return post, nil
}

func (s *PostService) GetByID(ctx context.Context, id int) (*model.Post, error) {
	// TODO: Получить пост по ID
	// Шаги:
	// 1. Получить пост через репозиторий
	// 2. Опционально: загрузить информацию об авторе
	// 3. Вернуть пост

	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error getting post: %s", err)
	}

	return post, nil
}

func (s *PostService) GetAll(ctx context.Context, limit, offset int) ([]*model.Post, int, error) {
	// TODO: Получить список постов с пагинацией
	// Шаги:
	// 1. Валидировать и нормализовать параметры пагинации (limit по умолчанию 10, максимум 100)
	// 2. Получить посты через репозиторий
	// 3. Получить общее количество для пагинации
	// 4. Опционально: обогатить данные информацией об авторах
	// 5. Вернуть посты и общее количество

	if limit < 1 || limit > 100 {
		return nil, 0, fmt.Errorf("limit cannot be less than 1 and greater than 100: %d", limit)
	}

	if offset < 0 {
		return nil, 0, ErrCommentNotFound
	}

	posts, err := s.postRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	countPosts, errCount := s.postRepo.GetTotalCount(ctx)
	if errCount != nil {
		return nil, 0, errCount
	}

	return posts, countPosts, nil
}

func (s *PostService) Update(ctx context.Context, id int, userID int, req *model.PostUpdateRequest) (*model.Post, error) {
	// TODO: Обновить пост
	// Шаги:
	// 1. Получить существующий пост
	// 2. Проверить что userID является автором (иначе ErrForbidden)
	// 3. Валидировать новые данные (если предоставлены)
	// 4. Обновить только измененные поля
	// 5. Сохранить через репозиторий
	// 6. Вернуть обновленный пост

	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error getting post: %s", err)
	}

	if userID != post.AuthorID {
		return nil, ErrUnauthorized
	}

	if errValid := validatePostUpdateRequest(req); errValid != nil {
		return nil, fmt.Errorf("validation error: %s", errValid)
	}

	post.Title = req.Title
	post.Content = req.Content
	post.UpdatedAt = time.Now().UTC()
	errUpdate := s.postRepo.Update(ctx, post)
	if errUpdate != nil {
		return nil, fmt.Errorf("error updating post: %s", errUpdate)
	}

	return post, nil
}

func (s *PostService) Delete(ctx context.Context, id int, userID int) error {
	// TODO: Удалить пост
	// Шаги:
	// 1. Найти пост и проверить существование
	// 2. Проверить что userID является автором
	// 3. Удалить через репозиторий
	// 4. Вернуть соответствующую ошибку при неудаче

	existsPost, errExists := s.postRepo.Exists(ctx, id)
	if errExists != nil {
		return fmt.Errorf("error getting post: %s", errExists)
	}
	if !existsPost {
		return ErrPostNotFound
	}

	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("error getting post: %s", err)
	}

	if userID != post.AuthorID {
		return ErrUnauthorized
	}

	errDelete := s.postRepo.Delete(ctx, id)
	if errDelete != nil {
		return fmt.Errorf("error deleting post: %s", errDelete)
	}

	return nil
}

func (s *PostService) GetByAuthor(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, int, error) {
	// TODO: Получить посты конкретного автора
	// Шаги:
	// 1. Валидировать параметры пагинации
	// 2. Получить посты автора через репозиторий
	// 3. Получить общее количество постов автора
	// 4. Опционально: добавить информацию об авторе к постам
	// 5. Вернуть результат с общим количеством

	if limit < 1 || limit > 100 {
		return nil, 0, fmt.Errorf("limit cannot be less than 1 and greater than 100: %d", limit)
	}

	if offset < 0 {
		return nil, 0, ErrCommentNotFound
	}

	posts, err := s.postRepo.GetByAuthorID(ctx, authorID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	countPosts, errCount := s.postRepo.GetTotalCount(ctx)
	if errCount != nil {
		return nil, 0, errCount
	}

	return posts, countPosts, nil
}

// validatePostCreateRequest проверяет корректность данных для создания поста
func validatePostCreateRequest(req *model.PostCreateRequest) error {
	// TODO: Реализовать валидацию title и content
	// 1. Валидация данных (title не пустой и <= 200 символов, content не пустой)

	if req.Title == "" {
		return fmt.Errorf("title is required")
	}
	if req.Content == "" {
		return fmt.Errorf("content is required")
	}

	if len(req.Title) > 200 {
		return fmt.Errorf("title is too long")
	}

	return nil
}

// validatePostUpdateRequest проверяет корректность данных для обновления поста
func validatePostUpdateRequest(req *model.PostUpdateRequest) error {
	// TODO: Реализовать валидацию опциональных полей

	if req.Title == "" {
		return fmt.Errorf("title is required")
	}
	if req.Content == "" {
		return fmt.Errorf("content is required")
	}

	if len(req.Title) > 200 {
		return fmt.Errorf("title is too long")
	}

	return nil
}

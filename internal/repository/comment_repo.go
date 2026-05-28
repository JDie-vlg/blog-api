package repository

import (
	"blog-api/internal/errors/apperrors"
	"blog-api/internal/model"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	ErrCommentNotFound = errors.New("comment not found")
)

// CommentRepo представляет репозиторий для работы с комментариями
type CommentRepo struct {
	db *sql.DB
}

// NewCommentRepo создает новый репозиторий комментариев
func NewCommentRepo(db *sql.DB) *CommentRepo {
	return &CommentRepo{db: db}
}

// Create создает новый комментарий
func (r *CommentRepo) Create(ctx context.Context, comment *model.Comment) error {
	// TODO: Реализовать создание комментария
	// 1. Подготовить SQL запрос INSERT INTO comments...
	// 2. Установить created_at и updated_at = time.Now()
	// 3. Выполнить запрос и получить ID созданной записи
	// 4. Установить ID в структуру comment
	//
	// HINT: Используйте QueryRowContext с RETURNING id
	// Пример запроса:
	// INSERT INTO comments (content, post_id, author_id, created_at, updated_at)
	// VALUES ($1, $2, $3, $4, $5) RETURNING id

	query := `
		INSERT INTO comments (content, post_id, author_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	now := time.Now()
	comment.CreatedAt = now
	comment.UpdatedAt = now

	// TODO: Выполнить запрос
	err := r.db.QueryRowContext(ctx, query,
		comment.Content, comment.PostID, comment.AuthorID,
		comment.CreatedAt, comment.UpdatedAt,
	).Scan(&comment.ID)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return fmt.Errorf("Insertion successful. No rows returned: %w", apperrors.ErrCommentNotFound)
		default:
			return fmt.Errorf("Failed create comment: %w", err)
		}
	}

	return nil
}

// GetByID получает комментарий по ID
func (r *CommentRepo) GetByID(ctx context.Context, id int) (*model.Comment, error) {
	// TODO: Реализовать получение комментария по ID
	// 1. Подготовить SQL запрос SELECT ... FROM comments WHERE id = $1
	// 2. Выполнить запрос
	// 3. Просканировать результат в структуру Comment
	// 4. Обработать случай sql.ErrNoRows -> вернуть ErrCommentNotFound

	query := `
		SELECT id, content, post_id, author_id, created_at, updated_at
		FROM comments
		WHERE id = $1
	`

	var comment model.Comment
	// TODO: Выполнить запрос и просканировать результат
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&comment.ID, &comment.Content, &comment.PostID,
		&comment.AuthorID, &comment.CreatedAt, &comment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.ErrCommentNotFound
		}
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}

	return &comment, nil
}

// GetByPostID получает комментарии к посту с пагинацией
func (r *CommentRepo) GetByPostID(ctx context.Context, postID int, limit, offset int) ([]*model.Comment, error) {
	// TODO: Реализовать получение комментариев к посту
	// 1. Подготовить SQL запрос с WHERE post_id = $1
	// 2. Добавить ORDER BY created_at ASC (комментарии по времени)
	// 3. Добавить LIMIT и OFFSET для пагинации
	// 4. Выполнить запрос и получить rows
	// 5. Итерировать по rows и собрать массив комментариев
	// 6. Не забудьте закрыть rows (defer rows.Close())
	//
	// HINT: Используйте QueryContext для получения множества записей
	// Пример запроса:
	// SELECT id, content, post_id, author_id, created_at, updated_at
	// FROM comments
	// WHERE post_id = $1
	// ORDER BY created_at ASC
	// LIMIT $2 OFFSET $3

	query := `
		SELECT id, content, post_id, author_id, created_at, updated_at
		FROM comments
		WHERE post_id = $1
		ORDER BY created_at ASC
		LIMIT $2 OFFSET $3
	`

	// TODO: Выполнить запрос
	rows, err := r.db.QueryContext(ctx, query, postID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}
	defer rows.Close()

	// TODO: Итерировать по результатам
	var comments []*model.Comment
	for rows.Next() {
		var comment model.Comment
		err := rows.Scan(
			&comment.ID, &comment.Content, &comment.PostID,
			&comment.AuthorID, &comment.CreatedAt, &comment.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}
		comments = append(comments, &comment)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate comments: %w", err)
	}

	return comments, nil
}

// GetCountByPostID получает количество комментариев к посту
func (r *CommentRepo) GetCountByPostID(ctx context.Context, postID int) (int, error) {
	// TODO: Реализовать подсчет комментариев к посту
	// HINT: SELECT COUNT(*) FROM comments WHERE post_id = $1

	query := `SELECT COUNT(*) FROM comments WHERE post_id = $1`

	var count int
	// TODO: Выполнить запрос
	err := r.db.QueryRowContext(ctx, query, postID).Scan(&count)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, apperrors.ErrCommentNotFound
		}
	}

	return count, nil
}

// Update обновляет комментарий
func (r *CommentRepo) Update(ctx context.Context, comment *model.Comment) error {
	// TODO: (Опционально) Реализовать обновление комментария
	// 1. Обновить только content и updated_at
	// 2. Использовать UPDATE comments SET content = $1, updated_at = $2 WHERE id = $3
	// 3. Проверить RowsAffected

	query := `
		UPDATE comments
		SET content = $1, updated_at = $2
		WHERE id = $3
	`

	comment.UpdatedAt = time.Now()

	// TODO: Выполнить запрос
	result, err := r.db.ExecContext(ctx, query,
		comment.Content, comment.UpdatedAt, comment.ID,
	)
	if err != nil {
		return fmt.Errorf("error updating comment: %w", err)
	}

	rowAffected, errRows := result.RowsAffected()
	if errRows != nil {
		return fmt.Errorf("Failed get rows affected: %w", errRows)
	}

	if rowAffected == 0 {
		return apperrors.ErrCommentNotFound
	}

	return nil
}

// Delete удаляет комментарий
func (r *CommentRepo) Delete(ctx context.Context, id int) error {
	// TODO: (Опционально) Реализовать удаление комментария
	// 1. DELETE FROM comments WHERE id = $1
	// 2. Проверить RowsAffected

	query := `DELETE FROM comments WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("error deleting comment: %w", err)
	}
	rowAffected, errRows := result.RowsAffected()
	if errRows != nil {
		return fmt.Errorf("Failed get rows affected: %w", errRows)
	}

	if rowAffected == 0 {
		return apperrors.ErrCommentNotFound
	}

	// TODO: Выполнить запрос

	return nil
}

// Exists(ctx context.Context, id int) (bool, error)
func (r *CommentRepo) Exists(ctx context.Context, id int) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM comments WHERE id = $1)`

	var exists bool
	// TODO: Выполнить запрос и получить результат
	err := r.db.QueryRowContext(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("Failed check existence: %w", err)
	}

	return exists, nil
}

// GetByAuthorID(ctx context.Context, authorID int, limit, offset int) ([]*model.Comment, error)
func (r *CommentRepo) GetByAuthorID(ctx context.Context, authorID int, limit, offset int) ([]*model.Comment, error) {
	query := `SELECT id, content, post_id, author_id, created_at
			FROM comments
			WHERE author_id = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, authorID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("Failed get author ID: %w", err)
	}
	defer rows.Close()

	var comments []*model.Comment
	for rows.Next() {
		var comment model.Comment
		errScan := rows.Scan(&comment.ID, &comment.Content, &comment.AuthorID, &comment.CreatedAt)
		if errScan != nil {
			return nil, fmt.Errorf("Failed get author: %w", errScan)
		}
		comments = append(comments, &comment)
	}

	return comments, nil
}

//GetCountByAuthorID(ctx context.Context, authorID int) (int, error)

func (r *CommentRepo) GetCountByAuthorID(ctx context.Context, authorID int) (int, error) {
	query := `SELECT COUNT(*) FROM comments WHERE author_id = $1`

	var count int
	err := r.db.QueryRowContext(ctx, query, authorID).Scan(&count)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, apperrors.ErrCommentNotFound
		}
	}

	return count, nil

}

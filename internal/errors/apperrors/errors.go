package apperrors

import "errors"

var (
	ErrUnauthorized       = errors.New("User unauthorized")
	ErrForbidden          = errors.New("Forbidden")
	ErrUserNotFound       = errors.New("User not found")
	ErrUserAlreadyExists  = errors.New("User already exists")
	ErrInvalidCredentials = errors.New("Invalid credentials")
	ErrPostNotFound       = errors.New("Post not found")
	ErrCommentNotFound    = errors.New("Comment not found")
	ErrInvalidPostID      = errors.New("Invalid post id")
)

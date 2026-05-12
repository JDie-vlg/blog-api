package service

import (
	"blog-api/internal/model"
	"context"
)

type UserServiceInterface interface {
	Register(ctx context.Context, req *model.UserCreateRequest) (*model.TokenResponse, error)
	Login(ctx context.Context, req *model.UserLoginRequest) (*model.TokenResponse, error)
	GetByID(ctx context.Context, id int) (*model.User, error)
}

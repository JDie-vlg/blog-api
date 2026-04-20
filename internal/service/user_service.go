package service

import (
	"blog-api/internal/model"
	"blog-api/internal/repository"
	"blog-api/pkg/auth"
	"context"
	"errors"
	"fmt"
	"regexp"
)

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
)

type UserService struct {
	userRepo   repository.UserRepository
	jwtManager *auth.JWTManager
}

func NewUserService(userRepo repository.UserRepository, jwtManager *auth.JWTManager) *UserService {
	return &UserService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

func (s *UserService) Register(ctx context.Context, req *model.UserCreateRequest) (*model.TokenResponse, error) {
	// TODO: Реализовать регистрацию пользователя
	// Шаги:
	// 1. Валидация входных данных (username >= 3 символов, email валидный, пароль >= 6 символов)
	// 2. Проверить уникальность email через репозиторий
	// 3. Проверить уникальность username через репозиторий
	// 4. Захешировать пароль используя пакет auth
	// 5. Создать модель пользователя с хешированным паролем
	// 6. Сохранить пользователя через репозиторий
	// 7. Сгенерировать JWT токен для нового пользователя
	// 8. Вернуть TokenResponse с токеном и данными пользователя

	if err := validateUserCreateRequest(req); err != nil {
		return nil, fmt.Errorf("validate error: %w", err)
	}

	existEmail, errEmail := s.userRepo.ExistsByEmail(ctx, req.Email)
	if errEmail != nil {
		return nil, fmt.Errorf("email exists error: %w", errEmail)
	}
	if existEmail {
		return nil, ErrUserAlreadyExists
	}

	existUsername, errUsername := s.userRepo.ExistsByUsername(ctx, req.Username)
	if errUsername != nil {
		return nil, fmt.Errorf("username exists error: %w", errUsername)
	}
	if existUsername {
		return nil, ErrUserAlreadyExists
	}

	hashPassword, errHashPassword := auth.HashPassword(req.Password)
	if errHashPassword != nil {
		return nil, fmt.Errorf("hashing password error: %w", errHashPassword)
	}

	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashPassword,
	}

	errCreateUser := s.userRepo.Create(ctx, user)
	if errCreateUser != nil {
		return nil, fmt.Errorf("create user error: %w", errCreateUser)
	}

	jwtToken, expireTime, errToken := s.jwtManager.GenerateToken(user.ID, user.Email, user.Username)
	if errToken != nil {
		return nil, fmt.Errorf("generate token error: %w", errToken)
	}

	tokenResponse := &model.TokenResponse{
		Token:    jwtToken,
		ExpireAt: expireTime,
		User:     user.ToResponse(),
	}

	return tokenResponse, nil
}

func (s *UserService) Login(ctx context.Context, req *model.UserLoginRequest) (*model.TokenResponse, error) {
	// TODO: Реализовать вход пользователя
	// Шаги:
	// 1. Валидация входных данных
	// 2. Найти пользователя по email через репозиторий
	// 3. Проверить пароль используя функцию из пакета auth
	// 4. Сгенерировать JWT токен при успешной аутентификации
	// 5. Вернуть TokenResponse
	// ВАЖНО: При ошибке не раскрывать, что именно неправильно (email или пароль)

	if err := validateUserLoginRequest(req); err != nil {
		return nil, fmt.Errorf("validate error: %w", err)
	}

	existEmail, errEmail := s.userRepo.ExistsByEmail(ctx, req.Email)
	if errEmail != nil {
		return nil, fmt.Errorf("email exists error: %w", errEmail)
	}
	if !existEmail {
		return nil, ErrInvalidCredentials
	}

	user, errUser := s.userRepo.GetByEmail(ctx, req.Email)
	if errUser != nil {
		return nil, fmt.Errorf("user not found: %w", ErrUserNotFound)
	}

	if !auth.CheckPassword(req.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	jwtToken, expireTime, errToken := s.jwtManager.GenerateToken(user.ID, user.Email, user.Username)
	if errToken != nil {
		return nil, fmt.Errorf("generate token error: %w", errToken)
	}

	tokenResponse := &model.TokenResponse{
		Token:    jwtToken,
		ExpireAt: expireTime,
		User:     user.ToResponse(),
	}

	return tokenResponse, nil
}

func (s *UserService) GetByID(ctx context.Context, id int) (*model.User, error) {
	// TODO: Получить пользователя по ID через репозиторий

	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user by id error: %w", err)
	}

	return user, nil
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	// TODO: Получить пользователя по email через репозиторий

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get user by email error: %w", err)
	}

	return user, nil
}

// validateUserCreateRequest проверяет корректность данных для регистрации
func validateUserCreateRequest(req *model.UserCreateRequest) error {
	// TODO: Реализовать проверку всех полей

	errValidateUsername := ValidateUsername(req.Username)
	if errValidateUsername != nil {
		return errValidateUsername
	}

	if req.Email == "" {
		return fmt.Errorf("email is required")
	}
	errValidateEmail := ValidateEmail(req.Email)
	if errValidateEmail != nil {
		return errValidateEmail
	}

	errPassword := auth.ValidatePasswordStrength(req.Password)
	if errPassword != nil {
		return fmt.Errorf("validate password error: %w", errPassword)
	}

	return nil
}

// validateUserLoginRequest проверяет корректность данных для входа
func validateUserLoginRequest(req *model.UserLoginRequest) error {
	// TODO: Реализовать проверку полей
	if req.Email == "" {
		return fmt.Errorf("email is required")
	}
	errValidateEmail := ValidateEmail(req.Email)
	if errValidateEmail != nil {
		return errValidateEmail
	}

	if req.Password == "" {
		return fmt.Errorf("password is required")
	}
	errPassword := auth.ValidatePasswordStrength(req.Password)
	if errPassword != nil {
		return fmt.Errorf("validate password error: %w", errPassword)
	}

	return nil
}

// ValidateEmail проверяет формат email (базовая проверка)
func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email is required")
	}

	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	emailValid, err := regexp.MatchString(pattern, email)
	if err != nil {
		return fmt.Errorf("Invalid email pattern %v", err)
	}
	if !emailValid {
		return fmt.Errorf("Invalid email pattern")
	}

	return nil
}

func ValidateUsername(username string) error {

	if len(username) < 3 {
		return fmt.Errorf("username is too short")
	}

	if len(username) > 24 {
		return fmt.Errorf("username is too long")
	}

	return nil
}

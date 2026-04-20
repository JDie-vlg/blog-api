package main

import (
	"blog-api/internal/handler"
	"blog-api/internal/middleware"
	"blog-api/internal/repository"
	"blog-api/internal/service"
	"blog-api/pkg/auth"
	"blog-api/pkg/database"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {
	// Загружаем конфигурацию из .env файла
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	// TODO: Загрузить конфигурацию из переменных окружения
	cfg := loadConfig()

	// TODO: Подключиться к базе данных
	//- Создать database.Config из параметров конфигурации
	//- Вызвать database.NewPostgresDB
	//- Обработать ошибки подключения
	//- Не забыть defer db.Close()
	DBConfig := database.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
	}

	dbPostgres, errDB := database.NewPostgresDB(DBConfig)
	if errDB != nil {
		log.Printf("Error connecting to database: %v", errDB)
	}

	defer func() {
		if err := dbPostgres.Close(); err != nil {
			log.Printf("Error closing database connection: %v", errDB)
		}
	}()

	// TODO: Выполнить миграции базы данных
	// - Вызвать database.Migrate(db)
	errMigration := database.Migrate(dbPostgres)
	if errMigration != nil {
		log.Printf("Error migrating database: %v", errMigration)
	}

	// TODO: Инициализировать JWT менеджер
	// - Создать jwtManager через auth.NewJWTManager
	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiryHours)

	// TODO: Создать слои приложения
	// 1. Репозитории (передать db)
	// 2. Сервисы (передать репозитории и jwtManager)
	// 3. Хендлеры (передать сервисы)
	// 4. Middleware (передать необходимые зависимости)
	userRepo := repository.NewUserRepo(dbPostgres)
	postRepo := repository.NewPostRepo(dbPostgres)
	commentRepo := repository.NewCommentRepo(dbPostgres)

	userService := service.NewUserService(userRepo, jwtManager)
	postService := service.NewPostService(postRepo, userRepo)
	commentService := service.NewCommentService(commentRepo, postRepo, userRepo)

	userHandler := handler.NewAuthHandler(userService)
	postHandler := handler.NewPostHandler(postService)
	commentHandler := handler.NewCommentHandler(commentService)

	// Настраиваем маршруты
	router := chi.NewRouter()

	// TODO: Настроить middleware
	// - Добавить глобальные middleware (logging, recovery, CORS)
	logger := log.New(os.Stdout, "[API] ", log.LstdFlags|log.Lmicroseconds)
	loggingMiddleware := middleware.NewLoggingMiddleware(logger)

	router.Use(loggingMiddleware.Logger)
	router.Use(loggingMiddleware.Recovery)
	router.Use(loggingMiddleware.CORS)

	authMiddleware := middleware.NewAuthMiddleware(jwtManager)

	// TODO: Настроить маршруты
	// Публичные эндпоинты:
	// - POST /api/register
	// - POST /api/login
	// - GET /api/posts
	// - GET /api/posts/{id}
	// - GET /api/posts/{id}/comments
	//
	// Защищенные эндпоинты (требуют JWT):
	// - POST /api/posts
	// - PUT /api/posts/{id}
	// - DELETE /api/posts/{id}
	// - POST /api/posts/{id}/comments

	router.Route("/api", func(r chi.Router) {
		r.Post("/login", userHandler.Login)
		r.Post("/register", userHandler.Register)

		r.Route("/posts", func(r chi.Router) {
			r.Get("/", postHandler.GetAll)
			r.Get("/{id}", postHandler.GetByID)
			r.Get("/{id}/comments", commentHandler.GetByPost)

			r.Group(func(r chi.Router) {
				r.Use(authMiddleware.RequireAuth)

				r.Post("/", postHandler.Create)
				r.Put("/{id}", postHandler.Update)
				r.Delete("/{id}", postHandler.Delete)

				r.Post("/{id}/comments", commentHandler.Create)
				//r.Put("/comments/{id}", commentHandler.Update)
				//r.Delete("/comments/{id}", commentHandler.Delete)
			})
		})
	})

	// Health check эндпоинт
	router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"blog-api"}`))
	})

	// TODO: Запустить HTTP сервер
	// - Сформировать адрес из конфигурации
	// - Вывести информацию о запуске
	// - Запустить сервер и обработать ошибки

	port := strconv.Itoa(cfg.ServerPort)
	log.Printf("Listening on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))

}

// Config представляет конфигурацию приложения
type Config struct {
	// Server
	ServerHost string
	ServerPort int

	// Database
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// JWT
	JWTSecret      string
	JWTExpiryHours int

	// Cache
	CacheTTLMinutes int
}

// loadConfig загружает конфигурацию из переменных окружения
func loadConfig() *Config {
	// TODO: Реализовать загрузку всех параметров конфигурации
	// Использовать вспомогательные функции getEnv и getEnvAsInt
	// Установить разумные значения по умолчанию
	return &Config{
		ServerHost:      getEnv("SERVER_HOST", "0.0.0.0"),
		ServerPort:      getEnvAsInt("SERVER_PORT", 8080),
		DBHost:          getEnv("DB_HOST", "127.0.0.1"),
		DBPort:          getEnvAsInt("DB_PORT", 5438),
		DBUser:          getEnv("DB_USER", "bloguser"),
		DBPassword:      getEnv("DB_PASSWORD", "blogpassword"),
		DBName:          getEnv("DB_NAME", "blogdb"),
		DBSSLMode:       getEnv("DB_SSL_MODE", "disable"),
		JWTSecret:       getEnv("JWT_SECRET", "secret"),
		JWTExpiryHours:  getEnvAsInt("JWT_EXPIRY_HOURS", 60),
		CacheTTLMinutes: getEnvAsInt("CACHE_TTL_MINUTES", 60),
	}
}

// getEnv получает значение переменной окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt получает значение переменной окружения как int или возвращает значение по умолчанию
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

package main

import (
	"blog-api/internal/handler"
	logger "blog-api/internal/logger"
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

	logger.EventLoggers.Start()
	defer logger.EventLoggers.Stop()

	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	cfg := loadConfig()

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

	errMigration := database.Migrate(dbPostgres)
	if errMigration != nil {
		log.Printf("Error migrating database: %v", errMigration)
	}

	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiryHours)

	userRepo := repository.NewUserRepo(dbPostgres)
	postRepo := repository.NewPostRepo(dbPostgres)
	commentRepo := repository.NewCommentRepo(dbPostgres)

	userService := service.NewUserService(userRepo, jwtManager)
	postService := service.NewPostService(postRepo, userRepo)
	commentService := service.NewCommentService(commentRepo, postRepo, userRepo)

	userHandler := handler.NewAuthHandler(userService)
	postHandler := handler.NewPostHandler(postService)
	commentHandler := handler.NewCommentHandler(commentService)

	router := chi.NewRouter()

	logger := log.New(os.Stdout, "[API] ", log.LstdFlags|log.Lmicroseconds)
	loggingMiddleware := middleware.NewLoggingMiddleware(logger)

	router.Use(middleware.ToMiddleware(loggingMiddleware.Logger))
	router.Use(middleware.ToMiddleware(loggingMiddleware.Recovery))
	router.Use(middleware.ToMiddleware(loggingMiddleware.CORS))

	authMiddleware := middleware.NewAuthMiddleware(jwtManager)

	router.Route("/api", func(r chi.Router) {
		r.Post("/login", userHandler.Login)
		r.Post("/register", userHandler.Register)

		r.Route("/posts", func(r chi.Router) {
			r.Get("/", postHandler.GetAll)
			r.Get("/{id}", postHandler.GetByID)
			r.Get("/{id}/comments", commentHandler.GetByPost)

			r.Group(func(r chi.Router) {
				r.Use(middleware.ToMiddleware(authMiddleware.RequireAuth))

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

	port := strconv.Itoa(cfg.ServerPort)
	log.Printf("Listening on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))

}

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

func loadConfig() *Config {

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

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

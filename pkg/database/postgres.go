package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

// Config содержит параметры подключения к PostgreSQL
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// NewPostgresDB создает новое подключение к PostgreSQL
func NewPostgresDB(cfg Config) (*sql.DB, error) {
	// TODO: Реализовать подключение к PostgreSQL
	// Шаги:
	// 1. Сформировать строку подключения (DSN) из параметров конфигурации
	// 2. Открыть соединение с БД используя sql.Open("postgres", dsn)
	// 3. Проверить соединение методом Ping()
	// 4. Настроить пул соединений (SetMaxOpenConns, SetMaxIdleConns)
	// 5. Вернуть подключение или ошибку
	dsn := GetDSN(cfg)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("error open database: %v", err)
	}
	errConnect := CheckConnection(db)
	if errConnect != nil {
		return nil, fmt.Errorf("Error connecting to database: %v", errConnect)
	}
	db.SetMaxOpenConns(15)
	db.SetMaxIdleConns(10)

	return db, nil
}

// Migrate выполняет миграции базы данных
func Migrate(db *sql.DB) error {
	// TODO: Реализовать применение миграций
	// Шаги:
	// 1. Создать таблицу users если не существует
	// 2. Создать таблицу posts если не существует
	// 3. Создать таблицу comments если не существует
	// 4. Создать необходимые индексы
	// 5. Вернуть ошибку если что-то пошло не так
	//
	// Структура таблиц:
	// - users: id, username, email, password_hash, created_at, updated_at
	// - posts: id, title, content, author_id, created_at, updated_at
	// - comments: id, content, post_id, author_id, created_at, updated_at
	usersTableQuery := `CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(30) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);`
	if _, err := db.Exec(usersTableQuery); err != nil {
		return err
	}

	postsTableQuery := `CREATE TABLE IF NOT EXISTS posts (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    author_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);`
	if _, err := db.Exec(postsTableQuery); err != nil {
		return err
	}

	commentsTableQuery := `CREATE TABLE IF NOT EXISTS comments (
    id SERIAL PRIMARY KEY,
    content TEXT NOT NULL,
    post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    author_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);`
	if _, err := db.Exec(commentsTableQuery); err != nil {
		return err
	}

	queries := []string{
		// TODO: Добавить SQL запросы для создания таблиц
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);`,
		`CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);`,

		`CREATE INDEX IF NOT EXISTS idx_post_author ON posts(author_id);`,
		`CREATE INDEX IF NOT EXISTS idx_post_create_at ON posts(created_at);`,
		`CREATE INDEX IF NOT EXISTS idx_comments_post ON posts(id);`,

		// Пример:
		// `CREATE TABLE IF NOT EXISTS users (...)`,
		// `CREATE TABLE IF NOT EXISTS posts (...)`,
		// `CREATE TABLE IF NOT EXISTS comments (...)`,
		// `CREATE INDEX IF NOT EXISTS ...`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("error creating table: %v", err)
		}
	}

	// TODO: Выполнить каждый запрос в транзакции

	return nil
}

// CheckConnection проверяет соединение с базой данных
func CheckConnection(db *sql.DB) error {
	// TODO: Реализовать проверку соединения
	// Использовать db.Ping() для проверки
	pingErr := db.Ping()
	if pingErr != nil {
		return fmt.Errorf("Error pinging database: %v", pingErr)
	}

	return nil
}

// GetDSN формирует строку подключения к PostgreSQL
func GetDSN(cfg Config) string {
	// TODO: Сформировать DSN строку
	// Формат: "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s"

	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s", cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)
}

// Close закрывает соединение с базой данных
func Close(db *sql.DB) error {
	// TODO: Корректно закрыть соединение
	if db == nil {
		return nil
	}

	if err := db.Close(); err != nil {
		return fmt.Errorf("Error closing database: %v", err)
	}

	log.Println("Closed database successfully")

	return nil
}

// TestConnection выполняет тестовый запрос к БД (опциональное задание)
func TestConnection(db *sql.DB) error {
	// TODO: Выполнить простой запрос для проверки работы БД
	// Например: SELECT 1
	var result int

	err := db.QueryRow(`SELECT 1`).Scan(&result)
	if err != nil {
		return fmt.Errorf("Test query dailed: %v", err)
	}

	return nil
}

var db *sql.DB

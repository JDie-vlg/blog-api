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

func NewPostgresDB(cfg Config) (*sql.DB, error) {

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

func Migrate(db *sql.DB) error {

	usersTableQuery := `CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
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
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);`,
		`CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);`,

		`CREATE INDEX IF NOT EXISTS idx_post_author ON posts(author_id);`,
		`CREATE INDEX IF NOT EXISTS idx_post_create_at ON posts(created_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_comments_post ON posts(id);`,
		`CREATE INDEX IF NOT EXISTS idx_comments_post_id ON comments(post_id);`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("error creating table index: %v", err)
		}
	}

	//queriesFK := []string{
	//	`ALTER TABLE posts
	//	ADD CONSTRAINT fk_post_author
	//	FOREIGN KEY (author_id)
	//	REFERENCES users(id)
	//	ON DELETE CASCADE;`,
	//	`ALTER TABLE comments
	//	ADD CONSTRAINT fk_comment_post
	//	FOREIGN KEY (post_id)
	//	REFERENCES posts(id)
	//	ON DELETE CASCADE;`,
	//	`ALTER TABLE comments
	//	ADD CONSTRAINT fk_comment_author
	//	FOREIGN KEY (author_id)
	//	REFERENCES users(id)
	//	ON DELETE CASCADE;`,
	//}

	queriesFK := []string{
		`DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1
				FROM information_schema.table_constraints
				WHERE constraint_name = 'fk_post_author'
				AND table_name = 'posts'
			) THEN 
					ALTER TABLE posts
					ADD CONSTRAINT fk_post_author
					FOREIGN KEY (author_id)
					REFERENCES users(id)
					ON DELETE CASCADE;
			END IF;
		END $$;`,
		`DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1
				FROM information_schema.table_constraints
				WHERE constraint_name = 'fk_comment_post'
				AND table_name = 'comments'
			) THEN
					ALTER TABLE comments
					ADD CONSTRAINT fk_comment_post
					FOREIGN KEY (post_id)
					REFERENCES posts(id)
					ON DELETE CASCADE;
			END IF;
		END $$;`,
		`
		DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1
				FROM information_schema.table_constraints
				WHERE constraint_name = 'fk_post_author'
				AND table_name = 'posts'
			) THEN
					ALTER TABLE posts
					ADD CONSTRAINT fk_post_author
					FOREIGN KEY (author_id)
					REFERENCES users(id)
					ON DELETE CASCADE;
			END IF;
		END $$;`,
	}

	for _, query := range queriesFK {
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("error creating table fk: %v", err)
		}
	}

	return nil
}

func CheckConnection(db *sql.DB) error {

	pingErr := db.Ping()
	if pingErr != nil {
		return fmt.Errorf("Error pinging database: %v", pingErr)
	}

	return nil
}

func GetDSN(cfg Config) string {

	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s", cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)
}

func Close(db *sql.DB) error {

	if db == nil {
		return nil
	}

	if err := db.Close(); err != nil {
		return fmt.Errorf("Error closing database: %v", err)
	}

	log.Println("Closed database successfully")

	return nil
}

func TestConnection(db *sql.DB) error {

	var result int

	err := db.QueryRow(`SELECT 1`).Scan(&result)
	if err != nil {
		return fmt.Errorf("Test query dailed: %v", err)
	}

	return nil
}

var db *sql.DB

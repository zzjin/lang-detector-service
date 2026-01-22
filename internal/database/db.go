package database

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// Config holds database configuration.
// DSN example: postgres://user:pass@localhost:5432/langdetector?sslmode=disable
type Config struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		DSN:             "",
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
	}
}

// Connect establishes a database connection.
func Connect(config *Config) (*sqlx.DB, error) {
	db, err := sqlx.Connect("postgres", config.DSN)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	return db, nil
}

// InitSchema initializes the cache schema.
func InitSchema(db *sqlx.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS detection_cache (
		id SERIAL PRIMARY KEY,
		repo_url VARCHAR(500) NOT NULL,
		ref VARCHAR(255) NOT NULL DEFAULT 'HEAD',
		language VARCHAR(50) NOT NULL,
		confidence DECIMAL(5,4) NOT NULL,
		evidence TEXT,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE (repo_url, ref)
	);

	CREATE INDEX IF NOT EXISTS idx_detection_cache_repo_ref ON detection_cache(repo_url, ref);
	CREATE INDEX IF NOT EXISTS idx_detection_cache_created_at ON detection_cache(created_at DESC);
	`

	_, err := db.Exec(schema)
	return err
}

// Close closes the database connection.
func Close(db *sqlx.DB) error {
	if db != nil {
		return db.Close()
	}
	return nil
}

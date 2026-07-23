package storage

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB wraps the PostgreSQL connection pool.
type DB struct {
	Pool *pgxpool.Pool
}

// NewDB creates a new PostgreSQL connection pool and runs migrations.
func NewDB(ctx context.Context, connString string) (*DB, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("failed to create pgx pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{Pool: pool}

	if err := db.RunMigrations(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("[storage] PostgreSQL connected and migrations applied")
	return db, nil
}

// Close shuts down the connection pool.
func (db *DB) Close() {
	db.Pool.Close()
}

// RunMigrations creates all required tables and indexes.
func (db *DB) RunMigrations(ctx context.Context) error {
	migrations := []string{
		// Pages table — stores crawled page metadata
		`CREATE TABLE IF NOT EXISTS pages (
			id              BIGSERIAL PRIMARY KEY,
			url             TEXT UNIQUE NOT NULL,
			canonical_url   TEXT,
			title           TEXT,
			description     TEXT,
			language        TEXT DEFAULT 'en',
			raw_text        TEXT,
			word_count      INT DEFAULT 0,
			content_hash    TEXT NOT NULL,
			links           TEXT[],
			status_code     INT DEFAULT 0,
			last_crawl_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,

		`CREATE INDEX IF NOT EXISTS idx_pages_url ON pages(url)`,
		`CREATE INDEX IF NOT EXISTS idx_pages_content_hash ON pages(content_hash)`,
		`CREATE INDEX IF NOT EXISTS idx_pages_last_crawl ON pages(last_crawl_at)`,

		// Inverted index table — maps terms to pages with frequencies and positions
		`CREATE TABLE IF NOT EXISTS inverted_index (
			term        TEXT NOT NULL,
			page_id     BIGINT NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
			frequency   INT NOT NULL,
			positions   INT[] NOT NULL,
			PRIMARY KEY (term, page_id)
		)`,

		`CREATE INDEX IF NOT EXISTS idx_inverted_term ON inverted_index(term)`,
		`CREATE INDEX IF NOT EXISTS idx_inverted_page ON inverted_index(page_id)`,

		// Document frequency cache for TF-IDF
		`CREATE TABLE IF NOT EXISTS doc_frequency (
			term        TEXT PRIMARY KEY,
			doc_count   INT NOT NULL DEFAULT 0
		)`,

		`CREATE INDEX IF NOT EXISTS idx_doc_freq_term ON doc_frequency(term)`,
	}

	for _, m := range migrations {
		if _, err := db.Pool.Exec(ctx, m); err != nil {
			return fmt.Errorf("migration failed: %s: %w", m[:60], err)
		}
	}

	return nil
}

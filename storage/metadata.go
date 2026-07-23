package storage

import (
	"context"
	"fmt"
	"time"
)

// Page represents a crawled page stored in PostgreSQL.
type Page struct {
	ID           int64
	URL          string
	CanonicalURL string
	Title        string
	Description  string
	Language     string
	RawText      string
	WordCount    int
	ContentHash  string
	Links        []string
	StatusCode   int
	LastCrawlAt  time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// PageInput is the data used to insert or update a page.
type PageInput struct {
	URL          string
	CanonicalURL string
	Title        string
	Description  string
	Language     string
	RawText      string
	WordCount    int
	ContentHash  string
	Links        []string
	StatusCode   int
}

// UpsertPage inserts a new page or updates an existing one on URL conflict.
// Returns the page ID.
func (db *DB) UpsertPage(ctx context.Context, p PageInput) (int64, error) {
	query := `
		INSERT INTO pages (url, canonical_url, title, description, language, raw_text, word_count, content_hash, links, status_code, last_crawl_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW(), NOW())
		ON CONFLICT (url) DO UPDATE SET
			canonical_url = EXCLUDED.canonical_url,
			title         = EXCLUDED.title,
			description   = EXCLUDED.description,
			language      = EXCLUDED.language,
			raw_text      = EXCLUDED.raw_text,
			word_count    = EXCLUDED.word_count,
			content_hash  = EXCLUDED.content_hash,
			links         = EXCLUDED.links,
			status_code   = EXCLUDED.status_code,
			last_crawl_at = NOW(),
			updated_at    = NOW()
		RETURNING id
	`

	var id int64
	err := db.Pool.QueryRow(ctx, query,
		p.URL, p.CanonicalURL, p.Title, p.Description, p.Language,
		p.RawText, p.WordCount, p.ContentHash, p.Links, p.StatusCode,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert page %s: %w", p.URL, err)
	}
	return id, nil
}

// GetPageByURL retrieves a page by its URL.
func (db *DB) GetPageByURL(ctx context.Context, url string) (*Page, error) {
	query := `SELECT id, url, canonical_url, title, description, language, raw_text, word_count, content_hash, links, status_code, last_crawl_at, created_at, updated_at
		FROM pages WHERE url = $1`

	p := &Page{}
	err := db.Pool.QueryRow(ctx, query, url).Scan(
		&p.ID, &p.URL, &p.CanonicalURL, &p.Title, &p.Description, &p.Language,
		&p.RawText, &p.WordCount, &p.ContentHash, &p.Links, &p.StatusCode,
		&p.LastCrawlAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get page by url %s: %w", url, err)
	}
	return p, nil
}

// GetPageByID retrieves a page by its ID.
func (db *DB) GetPageByID(ctx context.Context, id int64) (*Page, error) {
	query := `SELECT id, url, canonical_url, title, description, language, raw_text, word_count, content_hash, links, status_code, last_crawl_at, created_at, updated_at
		FROM pages WHERE id = $1`

	p := &Page{}
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.URL, &p.CanonicalURL, &p.Title, &p.Description, &p.Language,
		&p.RawText, &p.WordCount, &p.ContentHash, &p.Links, &p.StatusCode,
		&p.LastCrawlAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get page by id %d: %w", id, err)
	}
	return p, nil
}

// ListPages retrieves a paginated list of pages ordered by last crawl time.
func (db *DB) ListPages(ctx context.Context, limit, offset int) ([]Page, error) {
	query := `SELECT id, url, canonical_url, title, description, language, raw_text, word_count, content_hash, links, status_code, last_crawl_at, created_at, updated_at
		FROM pages ORDER BY last_crawl_at DESC LIMIT $1 OFFSET $2`

	rows, err := db.Pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list pages: %w", err)
	}
	defer rows.Close()

	var pages []Page
	for rows.Next() {
		var p Page
		if err := rows.Scan(
			&p.ID, &p.URL, &p.CanonicalURL, &p.Title, &p.Description, &p.Language,
			&p.RawText, &p.WordCount, &p.ContentHash, &p.Links, &p.StatusCode,
			&p.LastCrawlAt, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan page: %w", err)
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

// GetTotalPages returns the total count of indexed pages.
func (db *DB) GetTotalPages(ctx context.Context) (int, error) {
	var count int
	err := db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM pages").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("get total pages: %w", err)
	}
	return count, nil
}

// GetStalePages returns pages that haven't been crawled since the given time.
func (db *DB) GetStalePages(ctx context.Context, since time.Time, limit int) ([]Page, error) {
	query := `SELECT id, url, canonical_url, title, description, language, raw_text, word_count, content_hash, links, status_code, last_crawl_at, created_at, updated_at
		FROM pages WHERE last_crawl_at < $1 ORDER BY last_crawl_at ASC LIMIT $2`

	rows, err := db.Pool.Query(ctx, query, since, limit)
	if err != nil {
		return nil, fmt.Errorf("get stale pages: %w", err)
	}
	defer rows.Close()

	var pages []Page
	for rows.Next() {
		var p Page
		if err := rows.Scan(
			&p.ID, &p.URL, &p.CanonicalURL, &p.Title, &p.Description, &p.Language,
			&p.RawText, &p.WordCount, &p.ContentHash, &p.Links, &p.StatusCode,
			&p.LastCrawlAt, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan stale page: %w", err)
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

package storage

import (
	"context"
	"fmt"
)

// DedupResult holds information about a duplicate check.
type DedupResult struct {
	IsDuplicate bool
	ExistingURL string
	ExistingID  int64
}

// CheckDuplicate checks if a page with the same content hash already exists.
// Used to avoid re-indexing identical content found at different URLs.
func (db *DB) CheckDuplicate(ctx context.Context, contentHash string, excludeURL string) (*DedupResult, error) {
	query := `SELECT id, url FROM pages WHERE content_hash = $1 AND url != $2 LIMIT 1`

	result := &DedupResult{}
	var id int64
	var url string

	err := db.Pool.QueryRow(ctx, query, contentHash, excludeURL).Scan(&id, &url)
	if err != nil {
		// No rows means no duplicate
		if err.Error() == "no rows in result set" {
			return &DedupResult{IsDuplicate: false}, nil
		}
		return nil, fmt.Errorf("check duplicate: %w", err)
	}

	result.IsDuplicate = true
	result.ExistingURL = url
	result.ExistingID = id
	return result, nil
}

// ContentHashExists checks if a given content hash exists in the database.
func (db *DB) ContentHashExists(ctx context.Context, contentHash string) (bool, error) {
	var exists bool
	err := db.Pool.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM pages WHERE content_hash = $1)", contentHash,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("content hash exists check: %w", err)
	}
	return exists, nil
}

// GetContentHash retrieves the stored content hash for a URL.
// Returns empty string if the URL is not found.
func (db *DB) GetContentHash(ctx context.Context, url string) (string, error) {
	var hash string
	err := db.Pool.QueryRow(ctx,
		"SELECT content_hash FROM pages WHERE url = $1", url,
	).Scan(&hash)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return "", nil
		}
		return "", fmt.Errorf("get content hash for %s: %w", url, err)
	}
	return hash, nil
}

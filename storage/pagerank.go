package storage

import (
	"context"
	"fmt"
	"log"
)

// InsertLinks stores outbound links from a page into the page_links edge table.
func (db *DB) InsertLinks(ctx context.Context, fromPageID int64, links []string) error {
	if len(links) == 0 {
		return nil
	}

	// Clear old links for this page
	_, err := db.Pool.Exec(ctx, "DELETE FROM page_links WHERE from_page_id = $1", fromPageID)
	if err != nil {
		return fmt.Errorf("clear old links for page %d: %w", fromPageID, err)
	}

	// Batch insert new links
	for _, link := range links {
		_, err := db.Pool.Exec(ctx,
			`INSERT INTO page_links (from_page_id, to_url) VALUES ($1, $2)
			 ON CONFLICT DO NOTHING`,
			fromPageID, link,
		)
		if err != nil {
			return fmt.Errorf("insert link %s from page %d: %w", link, fromPageID, err)
		}
	}

	return nil
}

// ComputePageRank runs the iterative PageRank algorithm on the link graph.
// Parameters:
//   - iterations: number of power method iterations (typically 20)
//   - damping: damping factor (typically 0.85)
func (db *DB) ComputePageRank(ctx context.Context, iterations int, damping float64) error {
	// Step 1: Load all page IDs
	rows, err := db.Pool.Query(ctx, "SELECT id FROM pages")
	if err != nil {
		return fmt.Errorf("load page IDs: %w", err)
	}
	defer rows.Close()

	var pageIDs []int64
	pageIndex := make(map[int64]int) // pageID → index
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan page ID: %w", err)
		}
		pageIndex[id] = len(pageIDs)
		pageIDs = append(pageIDs, id)
	}
	rows.Close()

	n := len(pageIDs)
	if n == 0 {
		return nil
	}

	log.Printf("[pagerank] Computing PageRank for %d pages (%d iterations, damping=%.2f)", n, iterations, damping)

	// Step 2: Build adjacency list from page_links
	// Resolve to_url → to_page_id via the pages table
	linkRows, err := db.Pool.Query(ctx,
		`SELECT pl.from_page_id, p.id AS to_page_id
		 FROM page_links pl
		 JOIN pages p ON p.url = pl.to_url
		 WHERE pl.from_page_id = ANY($1)`,
		pageIDs,
	)
	if err != nil {
		return fmt.Errorf("load link graph: %w", err)
	}
	defer linkRows.Close()

	// outlinks[fromIndex] = list of toIndex
	outlinks := make(map[int][]int)
	for linkRows.Next() {
		var fromID, toID int64
		if err := linkRows.Scan(&fromID, &toID); err != nil {
			return fmt.Errorf("scan link: %w", err)
		}
		fromIdx, okFrom := pageIndex[fromID]
		toIdx, okTo := pageIndex[toID]
		if okFrom && okTo && fromIdx != toIdx {
			outlinks[fromIdx] = append(outlinks[fromIdx], toIdx)
		}
	}
	linkRows.Close()

	// Count outlinks per page
	outlinkCount := make([]int, n)
	for i := 0; i < n; i++ {
		outlinkCount[i] = len(outlinks[i])
	}

	// Step 3: Iterative PageRank
	rank := make([]float64, n)
	newRank := make([]float64, n)
	initialRank := 1.0 / float64(n)

	for i := range rank {
		rank[i] = initialRank
	}

	for iter := 0; iter < iterations; iter++ {
		// Compute dangling node mass (pages with no outlinks)
		danglingMass := 0.0
		for i := 0; i < n; i++ {
			if outlinkCount[i] == 0 {
				danglingMass += rank[i]
			}
		}

		basePR := (1.0-damping)/float64(n) + damping*danglingMass/float64(n)

		for i := 0; i < n; i++ {
			newRank[i] = basePR
		}

		// Distribute rank through outlinks
		for from := 0; from < n; from++ {
			if outlinkCount[from] == 0 {
				continue
			}
			share := damping * rank[from] / float64(outlinkCount[from])
			for _, to := range outlinks[from] {
				newRank[to] += share
			}
		}

		// Swap
		rank, newRank = newRank, rank
	}

	// Step 4: Write ranks back to the database
	for i, pageID := range pageIDs {
		_, err := db.Pool.Exec(ctx,
			"UPDATE pages SET pagerank = $1 WHERE id = $2",
			rank[i], pageID,
		)
		if err != nil {
			return fmt.Errorf("update pagerank for page %d: %w", pageID, err)
		}
	}

	log.Printf("[pagerank] PageRank computed — max=%.6f, min=%.6f", maxFloat(rank), minFloat(rank))
	return nil
}

// GetPageRank returns the pagerank score for a page.
func (db *DB) GetPageRank(ctx context.Context, pageID int64) (float64, error) {
	var rank float64
	err := db.Pool.QueryRow(ctx, "SELECT pagerank FROM pages WHERE id = $1", pageID).Scan(&rank)
	if err != nil {
		return 0, fmt.Errorf("get pagerank for page %d: %w", pageID, err)
	}
	return rank, nil
}

func maxFloat(a []float64) float64 {
	if len(a) == 0 {
		return 0
	}
	m := a[0]
	for _, v := range a[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

func minFloat(a []float64) float64 {
	if len(a) == 0 {
		return 0
	}
	m := a[0]
	for _, v := range a[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

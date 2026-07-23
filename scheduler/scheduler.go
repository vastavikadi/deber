package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/vastavikadi/deber/api"
	"github.com/vastavikadi/deber/config"
	"github.com/vastavikadi/deber/crawler"
	"github.com/vastavikadi/deber/embeddings"
	"github.com/vastavikadi/deber/index"
	"github.com/vastavikadi/deber/storage"
)

// Scheduler manages periodic re-crawling of indexed pages.
type Scheduler struct {
	cfg      *config.Config
	db       *storage.DB
	idx      *index.InvertedIndex
	embedder *embeddings.Embedder
	vstore   *embeddings.VectorStore
	cron     *cron.Cron
}

// NewScheduler creates a new re-crawl scheduler.
func NewScheduler(
	cfg *config.Config,
	db *storage.DB,
	idx *index.InvertedIndex,
	embedder *embeddings.Embedder,
	vstore *embeddings.VectorStore,
) *Scheduler {
	return &Scheduler{
		cfg:      cfg,
		db:       db,
		idx:      idx,
		embedder: embedder,
		vstore:   vstore,
		cron:     cron.New(),
	}
}

// Start begins the scheduled re-crawling.
func (s *Scheduler) Start() error {
	_, err := s.cron.AddFunc(s.cfg.RecrawlInterval, s.recrawl)
	if err != nil {
		return err
	}

	log.Printf("[scheduler] Started with interval: %s", s.cfg.RecrawlInterval)
	s.cron.Start()
	return nil
}

// Stop shuts down the scheduler.
func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	log.Println("[scheduler] Stopped")
}

// recrawl checks for stale pages and re-crawls them.
func (s *Scheduler) recrawl() {
	ctx := context.Background()
	log.Println("[scheduler] Starting re-crawl cycle...")

	// Parse the recrawl interval to determine the staleness threshold
	staleBefore := time.Now().Add(-24 * time.Hour) // Default 24h

	stalePages, err := s.db.GetStalePages(ctx, staleBefore, 100)
	if err != nil {
		log.Printf("[scheduler] Error fetching stale pages: %v", err)
		return
	}

	if len(stalePages) == 0 {
		log.Println("[scheduler] No stale pages found")
		return
	}

	log.Printf("[scheduler] Found %d stale pages to re-crawl", len(stalePages))

	recrawled := 0
	unchanged := 0

	for _, page := range stalePages {
		// Re-crawl this specific page
		cfg := crawler.CrawlConfig{
			SeedURL:    page.URL,
			MaxWorkers: 1,
			MaxPages:   1,
			MaxDepth:   0, // Don't follow links during re-crawl
			SameDomain: true,
			RatePerSec: s.cfg.CrawlRatePerSec,
			BurstSize:  s.cfg.CrawlBurstSize,
			UserAgent:  s.cfg.CrawlUserAgent,
			Timeout:    s.cfg.CrawlTimeout,
		}

		results, err := crawler.Crawl(ctx, cfg)
		if err != nil {
			log.Printf("[scheduler] Re-crawl failed for %s: %v", page.URL, err)
			continue
		}

		for result := range results {
			// Compare content hash to detect changes
			oldHash, _ := s.db.GetContentHash(ctx, page.URL)
			if oldHash == result.ContentHash {
				// Content unchanged — just update the timestamp
				s.db.UpsertPage(ctx, storage.PageInput{
					URL:          page.URL,
					CanonicalURL: page.CanonicalURL,
					Title:        page.Title,
					Description:  page.Description,
					Language:     page.Language,
					RawText:      page.RawText,
					WordCount:    page.WordCount,
					ContentHash:  page.ContentHash,
					Links:        page.Links,
					StatusCode:   page.StatusCode,
				})
				unchanged++
				log.Printf("[scheduler] Unchanged: %s", page.URL)
			} else {
				// Content changed — re-run the full pipeline
				api.ProcessCrawl(ctx, cfg, s.cfg, s.db, s.idx, s.embedder, s.vstore)
				recrawled++
				log.Printf("[scheduler] Re-indexed: %s", page.URL)
			}
		}
	}

	log.Printf("[scheduler] Re-crawl complete — %d re-indexed, %d unchanged", recrawled, unchanged)
}

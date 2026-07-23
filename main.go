package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/vastavikadi/deber/api"
	"github.com/vastavikadi/deber/config"
	"github.com/vastavikadi/deber/crawler"
	"github.com/vastavikadi/deber/embeddings"
	"github.com/vastavikadi/deber/index"
	"github.com/vastavikadi/deber/nlp"
	"github.com/vastavikadi/deber/ranking"
	"github.com/vastavikadi/deber/scheduler"
	"github.com/vastavikadi/deber/storage"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	// Load configuration
	cfg := config.Load()

	switch command {
	case "crawl":
		if len(os.Args) < 3 {
			fmt.Println("Usage: deber crawl <url>")
			os.Exit(1)
		}
		runCrawl(cfg, os.Args[2])

	case "search":
		if len(os.Args) < 3 {
			fmt.Println("Usage: deber search <query>")
			os.Exit(1)
		}
		query := strings.Join(os.Args[2:], " ")
		runSearch(cfg, query)

	case "serve":
		runServer(cfg)

	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`
Deber — Distributed Search Engine

Usage:
  deber crawl <url>       Crawl a website and index its pages
  deber search <query>    Search the index from the command line
  deber serve             Start the HTTP API server with scheduler

Query Syntax:
  golang concurrency      Regular keyword search
  "exact phrase"          Phrase search (quotes required)
  -excluded               Exclude term from results
  +required               Term must appear in results
  NOT goroutine           Exclude term (boolean NOT)

Environment Variables:
  DATABASE_URL            PostgreSQL connection string
  HF_TOKEN                HuggingFace API token (required)
  QDRANT_HOST             Qdrant host (default: localhost)
  QDRANT_PORT             Qdrant gRPC port (default: 6334)
  CRAWL_MAX_WORKERS       Number of parallel crawler workers (default: 10)
  CRAWL_MAX_PAGES         Maximum pages per crawl (default: 1000)
  CRAWL_MAX_DEPTH         Maximum crawl depth (default: 5)
  CRAWL_CROSS_DOMAIN      Allow cross-domain crawling (default: false)
  CRAWL_RATE_PER_SEC      Requests per second per domain (default: 2)
  RANK_ALPHA_SPARSE       BM25 weight in hybrid blend (default: 0.35)
  RANK_BETA_SEMANTIC      Semantic weight in hybrid blend (default: 0.45)
  RANK_GAMMA_PAGERANK     PageRank weight in hybrid blend (default: 0.20)
  RANK_ADAPTIVE           Auto-adjust weights by query length (default: true)
  TITLE_BOOST_FACTOR      Title-field BM25 multiplier (default: 3.0)
  RECRAWL_INTERVAL        Re-crawl schedule, cron or @every (default: @every 24h)
  API_PORT                HTTP server port (default: 8080)
	`)
}

// initDeps initializes all shared dependencies.
func initDeps(cfg *config.Config) (*storage.DB, *index.InvertedIndex, *embeddings.Embedder, *embeddings.VectorStore) {
	ctx := context.Background()

	// PostgreSQL
	db, err := storage.NewDB(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("[init] PostgreSQL: %v", err)
	}

	// Inverted index
	idx := index.NewInvertedIndex(db.Pool)

	// HuggingFace embedder
	embedder, err := embeddings.NewEmbedder(cfg.HFModel)
	if err != nil {
		log.Fatalf("[init] Embedder: %v", err)
	}

	// Qdrant vector store
	vstore, err := embeddings.NewVectorStore(cfg.QdrantHost, cfg.QdrantPort)
	if err != nil {
		log.Fatalf("[init] Qdrant: %v", err)
	}

	// Ensure the collection exists
	if err := vstore.EnsureCollection(ctx, cfg.QdrantCollection, cfg.VectorDim); err != nil {
		log.Fatalf("[init] Qdrant collection: %v", err)
	}

	return db, idx, embedder, vstore
}

func runCrawl(cfg *config.Config, seedURL string) {
	if err := cfg.Validate(); err != nil {
		log.Fatalf("[crawl] Config error: %v", err)
	}

	db, idx, embedder, vstore := initDeps(cfg)
	defer db.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("[crawl] Interrupt received, shutting down...")
		cancel()
	}()

	crawlCfg := crawler.CrawlConfig{
		SeedURL:     seedURL,
		MaxWorkers:  cfg.CrawlMaxWorkers,
		MaxPages:    cfg.CrawlMaxPages,
		MaxDepth:    cfg.CrawlMaxDepth,
		SameDomain:  cfg.CrawlSameDomain,
		CrossDomain: cfg.CrawlCrossDomain,
		RatePerSec:  cfg.CrawlRatePerSec,
		BurstSize:   cfg.CrawlBurstSize,
		UserAgent:   cfg.CrawlUserAgent,
		Timeout:     cfg.CrawlTimeout,
	}

	log.Printf("[crawl] Starting crawl of %s (workers=%d, max_pages=%d, depth=%d)",
		seedURL, cfg.CrawlMaxWorkers, cfg.CrawlMaxPages, cfg.CrawlMaxDepth)

	api.ProcessCrawl(ctx, crawlCfg, cfg, db, idx, embedder, vstore)

	log.Println("[crawl] Done!")
}

func runSearch(cfg *config.Config, query string) {
	if err := cfg.Validate(); err != nil {
		log.Fatalf("[search] Config error: %v", err)
	}

	db, idx, embedder, vstore := initDeps(cfg)
	defer db.Close()

	ctx := context.Background()
	ranker := ranking.NewRanker(cfg, db, idx, vstore)

	// Parse the query
	parsed := nlp.ParseQuery(query)
	allTerms := parsed.AllTerms()

	if len(allTerms) == 0 && !parsed.HasPhrases() {
		fmt.Println("No valid search terms after processing.")
		return
	}

	fmt.Printf("Searching for: %s\n", strings.Join(allTerms, " "))
	if parsed.HasPhrases() {
		for _, phrase := range parsed.Phrases {
			fmt.Printf("  Phrase: \"%s\"\n", strings.Join(phrase, " "))
		}
	}
	if len(parsed.MustNot) > 0 {
		fmt.Printf("  Excluding: %s\n", strings.Join(parsed.MustNot, ", "))
	}
	fmt.Println("---")

	// BM25 search (with phrase support)
	var sparseHits []index.SearchHit
	if parsed.HasPhrases() {
		for _, phrase := range parsed.Phrases {
			phraseHits, err := idx.PhraseSearch(ctx, phrase)
			if err != nil {
				log.Printf("[search] Phrase search error: %v", err)
			}
			sparseHits = append(sparseHits, phraseHits...)
		}
	}
	if len(parsed.Terms) > 0 {
		termHits, err := idx.Search(ctx, parsed.Terms)
		if err != nil {
			log.Printf("[search] BM25 error: %v", err)
		}
		sparseHits = append(sparseHits, termHits...)
	}

	// Semantic search
	var semanticHits []embeddings.VectorResult
	queryVec, err := embedder.EmbedQuery(ctx, query)
	if err != nil {
		log.Printf("[search] Embedding error: %v", err)
	} else {
		semanticHits, err = vstore.Search(ctx, cfg.QdrantCollection, queryVec, 20)
		if err != nil {
			log.Printf("[search] Qdrant error: %v", err)
		}
	}

	// Rank results with adaptive parameters
	params := ranker.AdaptiveParams(allTerms)
	ranked, err := ranker.Rank(ctx, allTerms, sparseHits, semanticHits, params)
	if err != nil {
		log.Fatalf("[search] Ranking error: %v", err)
	}

	// Apply MustNot exclusions
	if len(parsed.MustNot) > 0 {
		filtered := ranked[:0]
		for _, r := range ranked {
			skip := false
			for _, term := range parsed.MustNot {
				if strings.Contains(strings.ToLower(r.Title), term) ||
					strings.Contains(strings.ToLower(r.Snippet), term) {
					skip = true
					break
				}
			}
			if !skip {
				filtered = append(filtered, r)
			}
		}
		ranked = filtered
	}

	if len(ranked) == 0 {
		fmt.Println("No results found.")
		return
	}

	fmt.Printf("Found %d results:\n\n", len(ranked))
	for i, r := range ranked {
		if i >= 10 {
			fmt.Printf("\n... and %d more results\n", len(ranked)-10)
			break
		}
		fmt.Printf("%d. %s\n", i+1, r.Title)
		fmt.Printf("   URL:      %s\n", r.URL)
		fmt.Printf("   Score:    %.4f (BM25: %.4f, Semantic: %.4f, PageRank: %.6f)\n",
			r.Score, r.SparseScore, r.SemanticScore, r.PageRank)
		if r.Snippet != "" {
			fmt.Printf("   %s\n", r.Snippet)
		}
		fmt.Println()
	}
}

func runServer(cfg *config.Config) {
	if err := cfg.Validate(); err != nil {
		log.Fatalf("[serve] Config error: %v", err)
	}

	db, idx, embedder, vstore := initDeps(cfg)
	defer db.Close()

	ranker := ranking.NewRanker(cfg, db, idx, vstore)

	// Start the scheduler
	sched := scheduler.NewScheduler(cfg, db, idx, embedder, vstore)
	if err := sched.Start(); err != nil {
		log.Fatalf("[serve] Scheduler: %v", err)
	}
	defer sched.Stop()

	// Start the API server
	srv := api.NewServer(cfg, db, idx, embedder, vstore, ranker)

	// Handle graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("[serve] Shutting down...")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		srv.Shutdown(ctx)
	}()

	if err := srv.Start(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("[serve] Server error: %v", err)
	}
}

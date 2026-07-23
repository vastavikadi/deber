package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration.
type Config struct {
	// PostgreSQL
	DatabaseURL string

	// Qdrant
	QdrantHost       string
	QdrantPort       int
	QdrantCollection string

	// HuggingFace
	HFToken   string
	HFModel   string
	VectorDim uint64

	// Crawler
	CrawlMaxWorkers  int
	CrawlMaxPages    int
	CrawlMaxDepth    int
	CrawlSameDomain  bool
	CrawlRatePerSec  float64
	CrawlBurstSize   int
	CrawlUserAgent   string
	CrawlTimeout     time.Duration
	CrawlCrossDomain bool

	// Ranking
	RankAlphaSparse   float64 // weight for BM25/sparse score
	RankBetaSemantic  float64 // weight for semantic/vector score
	RankGammaPageRank float64 // weight for PageRank authority score
	RankAdaptive      bool    // dynamically adjust weights based on query length
	TitleBoostFactor  float64 // multiplier for title-field matches (default 3.0)

	// API Server
	APIPort string

	// Scheduler
	RecrawlInterval string // cron expression or @every syntax
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		// PostgreSQL
		DatabaseURL: envOrDefault("DATABASE_URL", "postgres://postgres:<password>@localhost:5432/deber?sslmode=disable"),

		// Qdrant
		QdrantHost:       envOrDefault("QDRANT_HOST", "localhost"),
		QdrantPort:       envOrDefaultInt("QDRANT_PORT", 6334),
		QdrantCollection: envOrDefault("QDRANT_COLLECTION", "deber_vectors"),

		// HuggingFace
		HFToken:   os.Getenv("HF_TOKEN"),
		HFModel:   envOrDefault("HF_MODEL", "sentence-transformers/all-MiniLM-L6-v2"),
		VectorDim: uint64(envOrDefaultInt("VECTOR_DIM", 384)),

		// Crawler
		CrawlMaxWorkers:  envOrDefaultInt("CRAWL_MAX_WORKERS", 10),
		CrawlMaxPages:    envOrDefaultInt("CRAWL_MAX_PAGES", 1000),
		CrawlMaxDepth:    envOrDefaultInt("CRAWL_MAX_DEPTH", 5),
		CrawlSameDomain:  envOrDefaultBool("CRAWL_SAME_DOMAIN", true),
		CrawlRatePerSec:  envOrDefaultFloat("CRAWL_RATE_PER_SEC", 2.0),
		CrawlBurstSize:   envOrDefaultInt("CRAWL_BURST_SIZE", 5),
		CrawlUserAgent:   envOrDefault("CRAWL_USER_AGENT", "DeberBot/1.0 (+https://github.com/vastavikadi/deber)"),
		CrawlTimeout:     time.Duration(envOrDefaultInt("CRAWL_TIMEOUT_SEC", 30)) * time.Second,
		CrawlCrossDomain: envOrDefaultBool("CRAWL_CROSS_DOMAIN", false),

		// Ranking
		RankAlphaSparse:   envOrDefaultFloat("RANK_ALPHA_SPARSE", 0.35),
		RankBetaSemantic:  envOrDefaultFloat("RANK_BETA_SEMANTIC", 0.45),
		RankGammaPageRank: envOrDefaultFloat("RANK_GAMMA_PAGERANK", 0.20),
		RankAdaptive:      envOrDefaultBool("RANK_ADAPTIVE", true),
		TitleBoostFactor:  envOrDefaultFloat("TITLE_BOOST_FACTOR", 3.0),

		// API
		APIPort: envOrDefault("API_PORT", "8080"),

		// Scheduler
		RecrawlInterval: envOrDefault("RECRAWL_INTERVAL", "@every 24h"),
	}
}

// Validate checks that all required configuration values are present.
func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.HFToken == "" {
		return fmt.Errorf("HF_TOKEN is required — set the HF_TOKEN environment variable")
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envOrDefaultInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func envOrDefaultFloat(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

func envOrDefaultBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

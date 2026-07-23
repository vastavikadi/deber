package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/vastavikadi/deber/config"
	"github.com/vastavikadi/deber/embeddings"
	"github.com/vastavikadi/deber/index"
	"github.com/vastavikadi/deber/ranking"
	"github.com/vastavikadi/deber/storage"
)

// Server is the HTTP API server for the search engine.
type Server struct {
	cfg      *config.Config
	handlers *Handlers
	server   *http.Server
}

// NewServer creates a new API server.
func NewServer(
	cfg *config.Config,
	db *storage.DB,
	idx *index.InvertedIndex,
	embedder *embeddings.Embedder,
	vstore *embeddings.VectorStore,
	ranker *ranking.Ranker,
) *Server {
	handlers := NewHandlers(cfg, db, idx, embedder, vstore, ranker)

	mux := http.NewServeMux()

	// Register routes
	mux.HandleFunc("GET /api/search", handlers.HandleSearch)
	mux.HandleFunc("POST /api/crawl", handlers.HandleCrawl)
	mux.HandleFunc("GET /api/health", handlers.HandleHealth)
	mux.HandleFunc("GET /api/stats", handlers.HandleStats)

	// Wrap with middleware
	handler := corsMiddleware(loggingMiddleware(recoveryMiddleware(mux)))

	return &Server{
		cfg:      cfg,
		handlers: handlers,
		server: &http.Server{
			Addr:         ":" + cfg.APIPort,
			Handler:      handler,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 60 * time.Second,
			IdleTimeout:  120 * time.Second,
		},
	}
}

// Start begins listening for requests.
func (s *Server) Start() error {
	log.Printf("[api] Server starting on http://localhost:%s", s.cfg.APIPort)
	log.Printf("[api] Endpoints:")
	log.Printf("[api]   GET  /api/search?q=...&page=1&limit=10")
	log.Printf("[api]   POST /api/crawl   {\"seed_url\": \"...\", \"max_pages\": 100}")
	log.Printf("[api]   GET  /api/health")
	log.Printf("[api]   GET  /api/stats")

	return s.server.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

// loggingMiddleware logs each request.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("[api] %s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

// corsMiddleware adds CORS headers.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// recoveryMiddleware recovers from panics and returns a 500 error.
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[api] PANIC recovered: %v", err)
				writeJSON(w, http.StatusInternalServerError, ErrorResponse{
					Error: fmt.Sprintf("internal server error: %v", err),
					Code:  500,
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

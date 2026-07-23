package crawler

import (
	"sync"
)

// Frontier manages the URL queue and visited set for the crawler.
type Frontier struct {
	queue   chan CrawlTask
	visited sync.Map // map[string]struct{} for O(1) dedup
	closed  bool
	mu      sync.Mutex
}

// NewFrontier creates a new Frontier with the given buffer size.
func NewFrontier(bufferSize int) *Frontier {
	return &Frontier{
		queue: make(chan CrawlTask, bufferSize),
	}
}

// Push adds a task to the frontier if the URL hasn't been seen before.
// Returns true if the task was added, false if already visited.
func (f *Frontier) Push(task CrawlTask) bool {
	// Mark as seen; if already loaded, skip
	if _, loaded := f.visited.LoadOrStore(task.URL, struct{}{}); loaded {
		return false
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if f.closed {
		return false
	}

	// Non-blocking send — if buffer is full, drop the task
	select {
	case f.queue <- task:
		return true
	default:
		return false
	}
}

// Pop retrieves the next task from the frontier.
// Returns false if the frontier is closed and empty.
func (f *Frontier) Pop() (CrawlTask, bool) {
	task, ok := <-f.queue
	return task, ok
}

// Seen checks if a URL has already been visited.
func (f *Frontier) Seen(url string) bool {
	_, loaded := f.visited.Load(url)
	return loaded
}

// Close shuts down the frontier queue.
func (f *Frontier) Close() {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.closed {
		f.closed = true
		close(f.queue)
	}
}

// Len returns the current number of tasks in the queue (approximate).
func (f *Frontier) Len() int {
	return len(f.queue)
}

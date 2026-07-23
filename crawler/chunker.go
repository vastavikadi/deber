package crawler

import "strings"

const (
	// MaxWords is the maximum number of words per chunk.
	MaxWords = 350
	// Overlap is the number of words overlapping between consecutive chunks.
	Overlap = 50
)

// Chunker accumulates text and emits fixed-size overlapping chunks.
type Chunker struct {
	url   string
	title string

	buffer   []string
	headings []string
	node     string
	chunks   []Chunk
}

// Add adds text to the chunker, emitting chunks when the buffer reaches MaxWords.
func (c *Chunker) Add(text string, headings []string, node string) {
	words := strings.Fields(text)

	if len(c.buffer) == 0 {
		c.node = node
		c.headings = append([]string{}, headings...)
	}

	for len(words) > 0 {
		remain := MaxWords - len(c.buffer)
		if remain > len(words) {
			remain = len(words)
		}

		c.buffer = append(c.buffer, words[:remain]...)
		words = words[remain:]

		if len(c.buffer) >= MaxWords {
			c.Emit()
		}
	}
}

// Emit creates a chunk from the current buffer and resets with overlap.
func (c *Chunker) Emit() {
	if len(c.buffer) == 0 {
		return
	}

	c.chunks = append(c.chunks, Chunk{
		URL:         c.url,
		PageTitle:   c.title,
		HeadingPath: append([]string{}, c.headings...),
		Text:        strings.Join(c.buffer, " "),
		Words:       len(c.buffer),
		NodePath:    c.node,
	})

	if len(c.buffer) > Overlap {
		c.buffer = append(
			[]string{},
			c.buffer[len(c.buffer)-Overlap:]...,
		)
	} else {
		c.buffer = nil
	}
}

// Flush emits any remaining text in the buffer as a final chunk.
func (c *Chunker) Flush() {
	if len(c.buffer) > 0 {
		c.Emit()
	}
	c.buffer = nil
}

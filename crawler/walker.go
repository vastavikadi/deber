package crawler

import (
	"strings"

	"golang.org/x/net/html"
)

// ignored tags whose subtrees are skipped entirely during DOM walking.
var ignored = map[string]struct{}{
	"script":   {},
	"style":    {},
	"svg":      {},
	"canvas":   {},
	"iframe":   {},
	"noscript": {},
	"template": {},
	"picture":  {},
	"img":      {},
	"video":    {},
	"audio":    {},
	"button":   {},
	"nav":      {},
	"footer":   {},
	"form":     {},
	"input":    {},
	"select":   {},
	"textarea": {},
}

// blockTags are tags that produce distinct text blocks.
var blockTags = map[string]struct{}{
	"p":          {},
	"li":         {},
	"pre":        {},
	"code":       {},
	"blockquote": {},
	"td":         {},
	"th":         {},
	"dt":         {},
	"dd":         {},
	"div":        {},
	"section":    {},
	"article":    {},
	"main":       {},
	"aside":      {},
	"figcaption": {},
}

// headingLevel maps heading tags to their levels.
var headingLevel = map[string]int{
	"h1": 1,
	"h2": 2,
	"h3": 3,
	"h4": 4,
	"h5": 5,
	"h6": 6,
}

// Walker traverses the DOM tree, extracting text chunks and links.
type Walker struct {
	URL         string
	Title       string
	Description string
	Language    string

	headings []string
	chunker  Chunker
	links    []string // discovered outbound links
	textBuf  strings.Builder
}

// Walk recursively traverses the DOM tree starting from node n.
func (w *Walker) Walk(n *html.Node) {
	if n == nil {
		return
	}

	if n.Type == html.ElementNode {
		// Skip ignored tags entirely
		if _, ok := ignored[n.Data]; ok {
			return
		}

		// Extract links from <a> tags
		if n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					href := strings.TrimSpace(attr.Val)
					if href != "" && !strings.HasPrefix(href, "#") && !strings.HasPrefix(href, "javascript:") && !strings.HasPrefix(href, "mailto:") {
						w.links = append(w.links, href)
					}
				}
			}
		}

		// Handle headings — flush the current chunk and start a new context
		if level, ok := headingLevel[n.Data]; ok {
			w.chunker.Flush()
			w.setHeading(level, clean(nodeText(n)))
			return // Heading text captured via nodeText, don't double-walk children
		}

		// Handle block-level tags — extract text as a chunk
		if _, ok := blockTags[n.Data]; ok {
			text := clean(nodeText(n))
			if text != "" {
				w.chunker.Add(text, w.headings, nodeXPath(n))
				w.textBuf.WriteString(text)
				w.textBuf.WriteRune(' ')
			}
			return // Don't recurse into children since nodeText already captured them
		}
	}

	// For text nodes at the top level (not inside block tags), capture text
	if n.Type == html.TextNode {
		text := strings.TrimSpace(n.Data)
		if text != "" {
			w.textBuf.WriteString(text)
			w.textBuf.WriteRune(' ')
		}
	}

	// Recurse into children
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		w.Walk(c)
	}
}

// setHeading updates the heading hierarchy at the given level.
func (w *Walker) setHeading(level int, title string) {
	if title == "" {
		return
	}

	if len(w.headings) >= level {
		w.headings = w.headings[:level-1]
	}

	w.headings = append(w.headings, title)
}

// Flush finalizes the walker, emitting any remaining buffered chunk.
func (w *Walker) Flush() {
	w.chunker.Flush()
}

// GetChunks returns all text chunks collected during walking.
func (w *Walker) GetChunks() []Chunk {
	return w.chunker.chunks
}

// GetLinks returns all discovered outbound links.
func (w *Walker) GetLinks() []string {
	return w.links
}

// GetRawText returns the concatenated readable text from the page.
func (w *Walker) GetRawText() string {
	return clean(w.textBuf.String())
}

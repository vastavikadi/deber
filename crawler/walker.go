package crawler

import (
	"strings"

	"golang.org/x/net/html"
)

// ignored tags whose subtrees are skipped entirely during DOM text walking.
// NOTE: "nav" and "footer" are intentionally excluded — their links are
// valuable for crawling even though we skip their text for indexing.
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

// extractAllLinks walks the entire DOM tree (without skipping ANY elements)
// and collects all href attributes from <a> tags. This is decoupled from
// text extraction so that the text walker's skip/return-early logic
// never prevents link discovery.
func extractAllLinks(n *html.Node) []string {
	var links []string
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "a" {
			for _, attr := range node.Attr {
				if attr.Key == "href" {
					href := strings.TrimSpace(attr.Val)
					if href != "" && !strings.HasPrefix(href, "#") &&
						!strings.HasPrefix(href, "javascript:") &&
						!strings.HasPrefix(href, "mailto:") &&
						!strings.HasPrefix(href, "tel:") {
						links = append(links, href)
					}
				}
			}
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return links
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

// Walker traverses the DOM tree, extracting text chunks for indexing.
// Link extraction is handled separately by extractAllLinks().
type Walker struct {
	URL         string
	Title       string
	Description string
	Language    string

	headings []string
	chunker  Chunker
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



// GetRawText returns the concatenated readable text from the page.
func (w *Walker) GetRawText() string {
	return clean(w.textBuf.String())
}

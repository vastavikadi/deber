package crawler

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// Parse takes raw HTML bytes and extracts structured page data.
func Parse(pageURL string, body []byte) (*PageResult, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("parse HTML for %s: %w", pageURL, err)
	}

	result := &PageResult{
		URL: pageURL,
	}

	// Extract title
	result.Title = clean(doc.Find("title").First().Text())

	// Extract meta description
	result.Description = clean(strings.TrimSpace(
		doc.Find(`meta[name="description"]`).AttrOr("content", ""),
	))
	if result.Description == "" {
		result.Description = clean(strings.TrimSpace(
			doc.Find(`meta[property="og:description"]`).AttrOr("content", ""),
		))
	}

	// Extract language
	result.Language = doc.Find("html").AttrOr("lang", "en")
	if result.Language == "" {
		result.Language = "en"
	}

	// Extract canonical URL
	result.CanonicalURL = doc.Find(`link[rel="canonical"]`).AttrOr("href", pageURL)

	// Walk the DOM tree
	var w Walker
	w.URL = pageURL
	w.Title = result.Title
	w.Description = result.Description
	w.Language = result.Language
	w.chunker.url = pageURL
	w.chunker.title = result.Title

	bodyNode := doc.Find("body")
	if bodyNode.Length() > 0 {
		w.Walk(bodyNode.Get(0))
		w.Flush()
	}

	// Populate result
	result.RawText = w.GetRawText()
	result.Chunks = w.GetChunks()
	result.WordCount = len(strings.Fields(result.RawText))

	// Extract links from the ENTIRE DOM tree (decoupled from text extraction).
	// This walks all elements including <nav>, <footer>, block tags, etc.
	// that the text walker skips or returns early from.
	var rawLinks []string
	if bodyNode.Length() > 0 {
		rawLinks = extractAllLinks(bodyNode.Get(0))
	}
	result.Links = resolveLinks(pageURL, rawLinks)

	// Compute content hash for deduplication
	hash := sha256.Sum256([]byte(result.RawText))
	result.ContentHash = fmt.Sprintf("%x", hash)

	return result, nil
}

// ParseNode walks a specific html.Node (used internally).
func ParseNode(n *html.Node) string {
	return clean(nodeText(n))
}

// resolveLinks converts relative URLs to absolute using the page URL as base.
func resolveLinks(pageURL string, rawLinks []string) []string {
	base, err := url.Parse(pageURL)
	if err != nil {
		return rawLinks
	}

	seen := make(map[string]struct{})
	resolved := make([]string, 0, len(rawLinks))

	for _, raw := range rawLinks {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}

		ref, err := url.Parse(raw)
		if err != nil {
			continue
		}

		abs := base.ResolveReference(ref)

		// Normalize: strip fragment, ensure scheme
		abs.Fragment = ""
		if abs.Scheme != "http" && abs.Scheme != "https" {
			continue
		}

		absStr := abs.String()

		// Remove trailing slash for consistency
		absStr = strings.TrimRight(absStr, "/")

		if _, ok := seen[absStr]; ok {
			continue
		}
		seen[absStr] = struct{}{}
		resolved = append(resolved, absStr)
	}

	return resolved
}

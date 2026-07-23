package crawler

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// nodeText extracts all text content from an html.Node and its children.
func nodeText(n *html.Node) string {
	var b strings.Builder

	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			b.WriteString(node.Data)
			b.WriteRune(' ')
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}

	walk(n)
	return b.String()
}

// nodeXPath builds a simplified XPath-like path for an html.Node.
func nodeXPath(n *html.Node) string {
	var parts []string

	for n != nil {
		if n.Type == html.ElementNode {
			parts = append(parts, n.Data)
		}
		n = n.Parent
	}

	slices.Reverse(parts)
	return "/" + strings.Join(parts, "/")
}

// clean normalizes whitespace in a string — collapses runs of whitespace into
// single spaces and trims leading/trailing whitespace.
func clean(s string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
}
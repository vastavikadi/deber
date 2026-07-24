package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vastavikadi/deber/tui/styles"
)

// RenderResultCard renders a single search result as a styled card.
func RenderResultCard(result SearchResultData, selected bool, width int) string {
	cardStyle := styles.ResultCard
	if selected {
		cardStyle = styles.ResultCardSelected
	}

	if width > 6 {
		cardStyle = cardStyle.Width(width - 6) // account for border + padding
	}

	// Title line
	title := result.Title
	if title == "" {
		title = "Untitled"
	}
	titleStyle := styles.Title
	if selected {
		titleStyle = titleStyle.Foreground(styles.AccentGlow)
	}
	titleLine := titleStyle.Render(styles.GlyphResult + title)

	// URL line
	urlLine := lipgloss.NewStyle().
		Foreground(styles.AccentPrimary).
		Render(styles.GlyphLink + result.URL)

	// Snippet
	snippet := result.Snippet
	if snippet == "" {
		snippet = result.Description
	}
	if len(snippet) > 200 {
		snippet = snippet[:197] + "..."
	}
	snippetLine := styles.Muted.Render(snippet)

	// Score badges (if ShowScores is true)
	scoreLine := ""
	if result.ShowScores {
		badges := []string{
			styles.ScoreBadge(fmt.Sprintf("%.2f", result.Score), result.Score),
		}
		if result.SparseScore > 0 {
			badges = append(badges,
				styles.BadgeMuted.Render(fmt.Sprintf("BM25: %.2f", result.SparseScore)))
		}
		if result.SemanticScore > 0 {
			badges = append(badges,
				styles.BadgeMuted.Render(fmt.Sprintf("Sem: %.2f", result.SemanticScore)))
		}
		if result.PageRank > 0 {
			badges = append(badges,
				styles.BadgeMuted.Render(fmt.Sprintf("PR: %.4f", result.PageRank)))
		}
		scoreLine = strings.Join(badges, " ")
	}

	// Metadata line
	var metaParts []string
	if result.Language != "" {
		metaParts = append(metaParts, styles.Dim.Render(result.Language))
	}
	if result.LastCrawled != "" {
		metaParts = append(metaParts, styles.Dim.Render(styles.GlyphClock+result.LastCrawled))
	}
	metaLine := strings.Join(metaParts, styles.Dim.Render(styles.GlyphSep))

	// Assemble card content
	var parts []string
	parts = append(parts, titleLine)
	parts = append(parts, urlLine)
	if snippet != "" {
		parts = append(parts, snippetLine)
	}
	if scoreLine != "" {
		parts = append(parts, scoreLine)
	}
	if metaLine != "" {
		parts = append(parts, metaLine)
	}

	content := strings.Join(parts, "\n")
	return cardStyle.Render(content)
}

// SearchResultData holds the data needed to render a result card.
type SearchResultData struct {
	URL           string
	Title         string
	Description   string
	Snippet       string
	Score         float64
	SparseScore   float64
	SemanticScore float64
	PageRank      float64
	Language      string
	LastCrawled   string
	ShowScores    bool
}

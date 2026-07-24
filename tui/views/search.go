package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/vastavikadi/deber/tui/components"
	"github.com/vastavikadi/deber/tui/styles"
)

// SearchViewState holds all state for the search view.
type SearchViewState struct {
	Input         textinput.Model
	Results       []components.SearchResultData
	SelectedIndex int
	TotalHits     int
	Page          int
	Limit         int
	TimeTaken     string
	Query         string
	Loading       bool
	ErrorMsg      string
	HasSearched   bool
}

// NewSearchViewState creates a new search view state with initialized text input.
func NewSearchViewState() SearchViewState {
	ti := textinput.New()
	ti.Placeholder = "Search the web..."
	ti.CharLimit = 256
	ti.Width = 60
	ti.PromptStyle = lipgloss.NewStyle().Foreground(styles.AccentPrimary)
	ti.TextStyle = lipgloss.NewStyle().Foreground(styles.TextBright)
	ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(styles.TextDim)
	ti.Prompt = styles.GlyphSearch

	return SearchViewState{
		Input: ti,
		Page:  1,
		Limit: 10,
	}
}

// RenderSearchView renders the complete search view.
func RenderSearchView(state SearchViewState, width, height int) string {
	contentWidth := width
	if contentWidth < 20 {
		contentWidth = 20
	}

	// ─── Search Bar ──────────────────────────────────────────────────────
	searchBarStyle := styles.SearchInput
	if !state.Input.Focused() {
		searchBarStyle = styles.SearchInputUnfocused
	}
	searchBar := searchBarStyle.Width(contentWidth - 6).Render(state.Input.View())

	// ─── Results Area ────────────────────────────────────────────────────
	var resultsArea string

	if state.Loading {
		resultsArea = renderLoadingState(contentWidth, height-8)
	} else if state.ErrorMsg != "" {
		resultsArea = renderErrorState(state.ErrorMsg, contentWidth, height-8)
	} else if !state.HasSearched {
		resultsArea = renderEmptyState(contentWidth, height-8)
	} else if len(state.Results) == 0 {
		resultsArea = renderNoResults(state.Query, contentWidth, height-8)
	} else {
		resultsArea = renderResults(state, contentWidth, height-8)
	}

	// ─── Assemble ────────────────────────────────────────────────────────
	view := lipgloss.JoinVertical(lipgloss.Left,
		searchBar,
		"",
		resultsArea,
	)

	return view
}

// renderLoadingState shows an animated loading indicator.
func renderLoadingState(width, height int) string {
	spinner := lipgloss.NewStyle().
		Foreground(styles.AccentGlow).
		Render("◌ ◌ ◌  Searching...")

	return lipgloss.Place(width, height,
		lipgloss.Center, lipgloss.Center,
		spinner,
	)
}

// renderErrorState shows an error message.
func renderErrorState(msg string, width, height int) string {
	errorIcon := lipgloss.NewStyle().
		Foreground(styles.StatusError).
		Render("✗")

	errorMsg := lipgloss.NewStyle().
		Foreground(styles.StatusError).
		Render(msg)

	content := errorIcon + " " + errorMsg

	return lipgloss.Place(width, height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}

// renderEmptyState shows the initial search prompt.
func renderEmptyState(width, height int) string {
	icon := lipgloss.NewStyle().
		Foreground(styles.AccentMuted).
		Render("◈")

	prompt := lipgloss.NewStyle().
		Foreground(styles.TextDim).
		Render("Type a query and press Enter to search")

	examples := lipgloss.NewStyle().
		Foreground(styles.TextDim).
		Render(
			"\n\n" +
				styles.GlyphBullet + " golang concurrency       — keyword search\n" +
				styles.GlyphBullet + " \"exact phrase\"            — phrase search\n" +
				styles.GlyphBullet + " -excluded                 — exclude term\n" +
				styles.GlyphBullet + " +required                 — require term",
		)

	content := lipgloss.JoinVertical(lipgloss.Center,
		icon,
		"",
		prompt,
		examples,
	)

	return lipgloss.Place(width, height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}

// renderNoResults shows the no results state.
func renderNoResults(query string, width, height int) string {
	content := lipgloss.JoinVertical(lipgloss.Center,
		styles.Muted.Render("No results found for"),
		styles.Accent.Render(fmt.Sprintf(`"%s"`, query)),
		"",
		styles.Dim.Render("Try different keywords or check your query syntax"),
	)

	return lipgloss.Place(width, height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}

// renderResults renders the list of search results with pagination.
func renderResults(state SearchViewState, width, height int) string {
	// Header: result count + timing
	header := lipgloss.NewStyle().
		Foreground(styles.TextMuted).
		MarginBottom(1).
		Render(fmt.Sprintf("  %d results for %s  •  %s  •  page %d",
			state.TotalHits,
			styles.Accent.Render(fmt.Sprintf(`"%s"`, state.Query)),
			state.TimeTaken,
			state.Page,
		))

	// Render result cards
	var cards strings.Builder
	for i, result := range state.Results {
		selected := i == state.SelectedIndex
		card := components.RenderResultCard(result, selected, width)
		cards.WriteString(card)
		cards.WriteRune('\n')
	}

	// Pagination footer
	var paginationParts []string
	if state.Page > 1 {
		paginationParts = append(paginationParts,
			lipgloss.NewStyle().Foreground(styles.AccentPrimary).Render("← p prev"))
	}
	totalPages := (state.TotalHits + state.Limit - 1) / state.Limit
	paginationParts = append(paginationParts,
		styles.Dim.Render(fmt.Sprintf("page %d of %d", state.Page, totalPages)))
	if state.Page < totalPages {
		paginationParts = append(paginationParts,
			lipgloss.NewStyle().Foreground(styles.AccentPrimary).Render("n next →"))
	}
	pagination := strings.Join(paginationParts, "   ")

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		cards.String(),
		pagination,
	)
}

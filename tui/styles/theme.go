package styles

import "github.com/charmbracelet/lipgloss"

var (
	// Core backgrounds (layered depth, darkest → lightest)
	BgDeep    = lipgloss.Color("#0e0e12")
	BgBase    = lipgloss.Color("#16161d")
	BgSurface = lipgloss.Color("#1e1e2a")
	BgFloat   = lipgloss.Color("#262637")
	BgHover   = lipgloss.Color("#2e2e44")

	// Accent palette (indigo/purple gradient)
	AccentPrimary   = lipgloss.Color("#6c5ce7")
	AccentSecondary = lipgloss.Color("#a55eea")
	AccentGlow      = lipgloss.Color("#8b7cf7")
	AccentMuted     = lipgloss.Color("#4a3f8a")

	// Text colors
	TextBright = lipgloss.Color("#e8e6f0")
	TextNormal = lipgloss.Color("#b8b5c9")
	TextMuted  = lipgloss.Color("#706d83")
	TextDim    = lipgloss.Color("#4a475c")

	// Semantic colors
	StatusOnline  = lipgloss.Color("#2ecc71")
	StatusError   = lipgloss.Color("#e74c3c")
	StatusWarning = lipgloss.Color("#f39c12")
	StatusInfo    = lipgloss.Color("#3498db")

	// Score gradient
	ScoreHigh   = lipgloss.Color("#2ecc71")
	ScoreMedium = lipgloss.Color("#f1c40f")
	ScoreLow    = lipgloss.Color("#e74c3c")

	// Border colors
	BorderDim    = lipgloss.Color("#2a2a3d")
	BorderNormal = lipgloss.Color("#3d3d55")
	BorderFocus  = lipgloss.Color("#6c5ce7")
)

const (
	GlyphSearch   = "  "
	GlyphResult   = "◈ "
	GlyphArrowR   = " → "
	GlyphDot      = "●"
	GlyphDotSmall = "•"
	GlyphStar     = "★"
	GlyphCheck    = "✓"
	GlyphCross    = "✗"
	GlyphSpinner  = "◌"
	GlyphSep      = " │ "
	GlyphBullet   = "▸"
	GlyphUser     = " "
	GlyphGear     = " "
	GlyphHome     = " "
	GlyphLink     = " "
	GlyphClock    = " "
)

// PanelBase is the standard elevated panel.
var PanelBase = lipgloss.NewStyle().
	Background(BgSurface).
	Foreground(TextNormal).
	Border(lipgloss.RoundedBorder()).
	BorderForeground(BorderDim).
	Padding(1, 2)

// PanelFloat is a higher-elevation floating card.
var PanelFloat = lipgloss.NewStyle().
	Background(BgFloat).
	Foreground(TextNormal).
	Border(lipgloss.RoundedBorder()).
	BorderForeground(BorderNormal).
	Padding(1, 3)

// PanelFocused is a panel with accent border for focus state.
var PanelFocused = lipgloss.NewStyle().
	Background(BgFloat).
	Foreground(TextBright).
	Border(lipgloss.RoundedBorder()).
	BorderForeground(BorderFocus).
	Padding(1, 3)

// PanelGlass simulates a frosted glass effect using dimmed background.
var PanelGlass = lipgloss.NewStyle().
	Background(lipgloss.Color("#1a1a28")).
	Foreground(TextNormal).
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("#3a3a55")).
	Padding(1, 2)

// Text Styles

var (
	Title = lipgloss.NewStyle().
		Foreground(TextBright).
		Bold(true)

	TitleLarge = lipgloss.NewStyle().
			Foreground(TextBright).
			Bold(true).
			MarginBottom(1)

	Subtitle = lipgloss.NewStyle().
			Foreground(TextNormal)

	Muted = lipgloss.NewStyle().
		Foreground(TextMuted)

	Dim = lipgloss.NewStyle().
		Foreground(TextDim)

	Accent = lipgloss.NewStyle().
		Foreground(AccentPrimary).
		Bold(true)

	AccentGlowStyle = lipgloss.NewStyle().
			Foreground(AccentGlow)

	ErrorText = lipgloss.NewStyle().
			Foreground(StatusError)

	SuccessText = lipgloss.NewStyle().
			Foreground(StatusOnline)
)

// Badge Styles

var (
	BadgeAccent = lipgloss.NewStyle().
			Background(AccentPrimary).
			Foreground(lipgloss.Color("#ffffff")).
			Padding(0, 1).
			Bold(true)

	BadgeMuted = lipgloss.NewStyle().
			Background(BgHover).
			Foreground(TextNormal).
			Padding(0, 1)

	BadgeSuccess = lipgloss.NewStyle().
			Background(StatusOnline).
			Foreground(lipgloss.Color("#ffffff")).
			Padding(0, 1)

	BadgeError = lipgloss.NewStyle().
			Background(StatusError).
			Foreground(lipgloss.Color("#ffffff")).
			Padding(0, 1)
)

// SearchInput styles the search bar.
var SearchInput = lipgloss.NewStyle().
	Background(BgFloat).
	Foreground(TextBright).
	Border(lipgloss.RoundedBorder()).
	BorderForeground(AccentPrimary).
	Padding(0, 1)

// SearchInputUnfocused is the search bar when not focused.
var SearchInputUnfocused = lipgloss.NewStyle().
	Background(BgFloat).
	Foreground(TextMuted).
	Border(lipgloss.RoundedBorder()).
	BorderForeground(BorderDim).
	Padding(0, 1)

// ResultCard styles individual search result cards.
var ResultCard = lipgloss.NewStyle().
	Background(BgSurface).
	Border(lipgloss.RoundedBorder()).
	BorderForeground(BorderDim).
	Padding(0, 2).
	MarginBottom(1)

// ResultCardSelected styles the currently selected result card.
var ResultCardSelected = lipgloss.NewStyle().
	Background(BgHover).
	Border(lipgloss.RoundedBorder()).
	BorderForeground(AccentPrimary).
	Padding(0, 2).
	MarginBottom(1)

// Sidebar styles
var SidebarStyle = lipgloss.NewStyle().
	Background(BgSurface).
	Border(lipgloss.Border{
		Top:         "─",
		Bottom:      "─",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "╰",
		BottomRight: "╯",
	}).
	BorderForeground(BorderDim).
	Padding(1, 1)

var SidebarItem = lipgloss.NewStyle().
	Foreground(TextMuted).
	Padding(0, 1)

var SidebarItemActive = lipgloss.NewStyle().
	Foreground(AccentPrimary).
	Bold(true).
	Padding(0, 1)

// StatusBar at the bottom
var StatusBar = lipgloss.NewStyle().
	Background(BgBase).
	Foreground(TextMuted).
	Padding(0, 2)

// Layout Helpers

// AppContainer is the root container style.
var AppContainer = lipgloss.NewStyle().
	Background(BgDeep)

// ScoreColor returns the appropriate color for a score value (0.0 - 1.0).
func ScoreColor(score float64) lipgloss.Color {
	if score >= 0.7 {
		return ScoreHigh
	}
	if score >= 0.4 {
		return ScoreMedium
	}
	return ScoreLow
}

// ScoreBadge renders a score as a colored badge.
func ScoreBadge(label string, score float64) string {
	return lipgloss.NewStyle().
		Background(ScoreColor(score)).
		Foreground(lipgloss.Color("#000000")).
		Padding(0, 1).
		Render(label)
}

// Divider renders a horizontal divider line.
func Divider(width int) string {
	line := ""
	for i := 0; i < width; i++ {
		line += "─"
	}
	return Dim.Render(line)
}

// StatusDot renders a colored status indicator dot.
func StatusDot(color lipgloss.Color) string {
	return lipgloss.NewStyle().Foreground(color).Render(GlyphDot)
}

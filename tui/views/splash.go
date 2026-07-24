package views

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vastavikadi/deber/tui/styles"
)

// RenderSplash renders the welcome splash screen.
func RenderSplash(width, height int) string {
	// ASCII art logo
	logo := []string{
		"     ██████╗ ███████╗██████╗ ███████╗██████╗ ",
		"     ██╔══██╗██╔════╝██╔══██╗██╔════╝██╔══██╗",
		"     ██║  ██║█████╗  ██████╔╝█████╗  ██████╔╝",
		"     ██║  ██║██╔══╝  ██╔══██╗██╔══╝  ██╔══██╗",
		"     ██████╔╝███████╗██████╔╝███████╗██║  ██║",
		"     ╚═════╝ ╚══════╝╚═════╝ ╚══════╝╚═╝  ╚═╝",
	}

	// Render logo with gradient (top = bright accent, bottom = muted)
	var logoRendered strings.Builder
	colors := []lipgloss.Color{
		styles.AccentGlow,
		styles.AccentPrimary,
		styles.AccentPrimary,
		styles.AccentSecondary,
		styles.AccentMuted,
		styles.AccentMuted,
	}
	for i, line := range logo {
		color := colors[i%len(colors)]
		styled := lipgloss.NewStyle().
			Foreground(color).
			Bold(i < 2).
			Render(line)
		logoRendered.WriteString(styled)
		logoRendered.WriteRune('\n')
	}

	// Tagline
	tagline := lipgloss.NewStyle().
		Foreground(styles.TextMuted).
		Italic(true).
		Render("Search Engine")

	// Version badge
	version := styles.BadgeAccent.Render("v1.0.0")

	// Keyboard hints
	hints := lipgloss.NewStyle().
		Foreground(styles.TextDim).
		MarginTop(2).
		Render(
			"Press  /  to search  •  Ctrl+P  profile  •  Ctrl+,  settings  •  q  quit",
		)

	// Loading dots animation placeholder
	loading := lipgloss.NewStyle().
		Foreground(styles.AccentGlow).
		Render("◌ ◌ ◌")

	// Assemble centered content
	content := lipgloss.JoinVertical(lipgloss.Center,
		logoRendered.String(),
		"",
		tagline,
		version,
		"",
		loading,
		"",
		hints,
	)

	// Center in the available space
	return lipgloss.Place(width, height,
		lipgloss.Center, lipgloss.Center,
		content,
		lipgloss.WithWhitespaceBackground(styles.BgDeep),
	)
}

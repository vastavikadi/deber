package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vastavikadi/deber/tui/styles"
)

// StatusBarData holds the data to render in the status bar.
type StatusBarData struct {
	ServerStatus string // "online", "offline", "degraded"
	ServerURL    string
	TotalPages   int
	QueryTime    string
	View         string // Current view name
}

// RenderStatusBar renders the bottom status bar.
func RenderStatusBar(data StatusBarData, width int) string {
	barStyle := styles.StatusBar.Width(width)

	// Left section: connection status + server
	var statusDot string
	switch data.ServerStatus {
	case "online":
		statusDot = styles.StatusDot(styles.StatusOnline)
	case "degraded":
		statusDot = styles.StatusDot(styles.StatusWarning)
	default:
		statusDot = styles.StatusDot(styles.StatusError)
	}

	leftParts := []string{
		statusDot + " " + styles.Dim.Render(data.ServerURL),
	}
	if data.TotalPages > 0 {
		leftParts = append(leftParts,
			styles.Dim.Render(fmt.Sprintf("%d pages indexed", data.TotalPages)))
	}
	if data.QueryTime != "" {
		leftParts = append(leftParts,
			styles.Dim.Render(fmt.Sprintf("⚡ %s", data.QueryTime)))
	}

	left := strings.Join(leftParts, styles.Dim.Render(styles.GlyphSep))

	// Right section: key hints
	hints := []string{
		keyHint("/", "search"),
		keyHint("↑↓", "nav"),
		keyHint("⏎", "open"),
		keyHint("^P", "profile"),
		keyHint("^,", "settings"),
		keyHint("q", "quit"),
	}
	right := strings.Join(hints, " ")

	// Calculate spacing
	leftLen := lipgloss.Width(left)
	rightLen := lipgloss.Width(right)
	gap := width - leftLen - rightLen - 4 // padding
	if gap < 1 {
		gap = 1
	}
	spacer := strings.Repeat(" ", gap)

	return barStyle.Render(left + spacer + right)
}

// keyHint renders a key binding hint.
func keyHint(key, action string) string {
	k := lipgloss.NewStyle().
		Background(styles.BgHover).
		Foreground(styles.TextNormal).
		Padding(0, 0).
		Render(key)
	a := styles.Dim.Render(action)
	return k + " " + a
}

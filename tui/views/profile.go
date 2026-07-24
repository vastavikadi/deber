package views

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vastavikadi/deber/tui/components"
	"github.com/vastavikadi/deber/tui/styles"
)

// ProfileData holds the data for rendering the profile card.
type ProfileData struct {
	DisplayName string
	Username    string
	Pronouns    string
	StatusText  string
	MemberSince string
	AvatarPath  string
	AccentColor string
	ServerURL   string
	TotalPages  int
}

// RenderProfileView renders the Discord-inspired profile card.
func RenderProfileView(data ProfileData, width, height int) string {
	cardWidth := 56
	if width < cardWidth+10 {
		cardWidth = width - 10
	}
	if cardWidth < 30 {
		cardWidth = 30
	}

	// Banner
	// Gradient banner bar at the top of the card
	bannerColor := styles.AccentPrimary
	if data.AccentColor != "" {
		bannerColor = lipgloss.Color(data.AccentColor)
	}
	bannerBlock := ""
	for i := 0; i < cardWidth-2; i++ {
		bannerBlock += "█"
	}
	banner := lipgloss.NewStyle().
		Foreground(bannerColor).
		Render(bannerBlock)
	bannerLine2 := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#1a1a2e")).
		Render(strings.Repeat("▀", cardWidth-2))

	// Avatar
	avatar := components.RenderAvatar(data.AvatarPath, 14, 7)

	// Online status dot
	statusDot := styles.StatusDot(styles.StatusOnline)

	// Display Name + Badges
	displayName := lipgloss.NewStyle().
		Foreground(styles.TextBright).
		Bold(true).
		Render(data.DisplayName)

	var badges []string
	if data.Pronouns != "" {
		badges = append(badges,
			styles.BadgeMuted.Render(data.Pronouns))
	}
	badges = append(badges,
		styles.BadgeAccent.Render("◈ DEBER"))

	nameLine := displayName + "  " + strings.Join(badges, " ")

	// Username
	userLine := lipgloss.NewStyle().
		Foreground(styles.TextMuted).
		Render(data.Username)

	// Status Text
	statusText := ""
	if data.StatusText != "" {
		statusText = lipgloss.NewStyle().
			Foreground(styles.TextNormal).
			Italic(true).
			Render(data.StatusText)
	}

	// Member Since 
	memberSince := ""
	if data.MemberSince != "" {
		memberSince = lipgloss.NewStyle().
			Foreground(styles.TextDim).
			Render("Member Since  " + data.MemberSince)
	}

	// Connection Info 
	connHeader := lipgloss.NewStyle().
		Foreground(styles.TextMuted).
		Bold(true).
		Render("Connections")

	connServer := lipgloss.JoinHorizontal(lipgloss.Center,
		styles.StatusDot(styles.StatusOnline),
		" ",
		lipgloss.NewStyle().Foreground(styles.TextNormal).Render(data.ServerURL),
	)

	var connPages string
	if data.TotalPages > 0 {
		connPages = lipgloss.NewStyle().
			Foreground(styles.TextDim).
			Render(strings.Repeat(" ", 3) + "Pages indexed: " + lipgloss.NewStyle().
				Foreground(styles.AccentGlow).
				Render(strings.TrimSpace(formatNumber(data.TotalPages))))
	}

	// Dividers
	divider := styles.Divider(cardWidth - 8)

	// Assemble Card Content
	var parts []string
	parts = append(parts, banner)
	parts = append(parts, bannerLine2)
	parts = append(parts, "")
	parts = append(parts, lipgloss.JoinHorizontal(lipgloss.Top, avatar, "  "+statusDot))
	parts = append(parts, "")
	parts = append(parts, nameLine)
	parts = append(parts, userLine)
	if statusText != "" {
		parts = append(parts, "")
		parts = append(parts, statusText)
	}
	parts = append(parts, "")
	parts = append(parts, divider)
	if memberSince != "" {
		parts = append(parts, "")
		parts = append(parts, memberSince)
	}
	parts = append(parts, "")
	parts = append(parts, divider)
	parts = append(parts, "")
	parts = append(parts, connHeader)
	parts = append(parts, connServer)
	if connPages != "" {
		parts = append(parts, connPages)
	}

	content := strings.Join(parts, "\n")

	// Wrap in card panel
	card := styles.PanelFloat.
		Width(cardWidth).
		Render(content)

	// Back hint
	hint := styles.Dim.Render("  Esc  back")

	fullContent := lipgloss.JoinVertical(lipgloss.Center,
		card,
		"",
		hint,
	)

	// Center in the available space
	return lipgloss.Place(width, height,
		lipgloss.Center, lipgloss.Center,
		fullContent,
		lipgloss.WithWhitespaceBackground(styles.BgDeep),
	)
}

// formatNumber adds comma separators to a number.
func formatNumber(n int) string {
	if n < 1000 {
		return strings.TrimSpace(lipgloss.NewStyle().Render(strings.Repeat(" ", 0) + intToStr(n)))
	}

	s := intToStr(n)
	var result strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result.WriteRune(',')
		}
		result.WriteRune(c)
	}
	return result.String()
}

func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}

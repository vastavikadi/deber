package components

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/vastavikadi/deber/tui/styles"
)

// SidebarView represents which view is currently active.
type SidebarView int

const (
	ViewSearch SidebarView = iota
	ViewProfile
	ViewSettings
)

// SidebarItem represents a single sidebar navigation item.
type SidebarNavItem struct {
	Icon   string
	Label  string
	View   SidebarView
}

// DefaultSidebarItems returns the standard navigation items.
func DefaultSidebarItems() []SidebarNavItem {
	return []SidebarNavItem{
		{Icon: styles.GlyphSearch, Label: "Search", View: ViewSearch},
		{Icon: styles.GlyphUser, Label: "Profile", View: ViewProfile},
		{Icon: styles.GlyphGear, Label: "Settings", View: ViewSettings},
	}
}

// RenderSidebar renders the sidebar navigation.
func RenderSidebar(items []SidebarNavItem, activeView SidebarView, width, height int) string {
	sidebarStyle := styles.SidebarStyle.
		Width(width).
		Height(height)

	// Logo / Title
	logo := lipgloss.NewStyle().
		Foreground(styles.AccentPrimary).
		Bold(true).
		Padding(0, 1).
		MarginBottom(1).
		Render("◈ Deber")

	subtitle := styles.Dim.
		Padding(0, 1).
		MarginBottom(1).
		Render("Search Engine")

	// Divider
	divLine := styles.Divider(width - 4)

	// Nav items
	var navItems string
	for _, item := range items {
		itemStyle := styles.SidebarItem
		indicator := "  "
		if item.View == activeView {
			itemStyle = styles.SidebarItemActive
			indicator = lipgloss.NewStyle().
				Foreground(styles.AccentPrimary).
				Render("▸ ")
		}
		navItem := indicator + itemStyle.Render(item.Icon+item.Label)
		navItems += navItem + "\n"
	}

	// Status indicator at bottom
	status := lipgloss.NewStyle().
		Foreground(styles.TextDim).
		Padding(0, 1).
		Render(styles.GlyphDotSmall + " v1.0")

	// Assemble
	content := logo + "\n" +
		subtitle + "\n" +
		divLine + "\n\n" +
		navItems + "\n" +
		divLine + "\n" +
		status

	return sidebarStyle.Render(content)
}

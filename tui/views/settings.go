package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/vastavikadi/deber/tui/styles"
)

// SettingsField identifies which field is being edited.
type SettingsField int

const (
	FieldServerURL SettingsField = iota
	FieldUsername
	FieldDisplayName
	FieldPronouns
	FieldStatusText
	FieldAvatarPath
	FieldBackgroundImage
	FieldTransparency
	FieldAccentColor
	FieldCount // sentinel — total number of fields
)

// SettingsViewState holds all state for the settings view.
type SettingsViewState struct {
	Inputs       []textinput.Model
	ActiveField  SettingsField
	Saved        bool
	SaveError    string
	ShowPreview  bool
}

// FieldLabels maps settings fields to their display labels.
var FieldLabels = map[SettingsField]string{
	FieldServerURL:       "Server URL",
	FieldUsername:         "Username",
	FieldDisplayName:     "Display Name",
	FieldPronouns:        "Pronouns",
	FieldStatusText:      "Status Message",
	FieldAvatarPath:      "Avatar Image Path",
	FieldBackgroundImage: "Background Image",
	FieldTransparency:    "Transparency (0.0–1.0)",
	FieldAccentColor:     "Accent Color (hex)",
}

// FieldIcons maps settings fields to their icons.
var FieldIcons = map[SettingsField]string{
	FieldServerURL:       styles.GlyphLink,
	FieldUsername:         styles.GlyphUser,
	FieldDisplayName:     styles.GlyphUser,
	FieldPronouns:        styles.GlyphDotSmall + " ",
	FieldStatusText:      styles.GlyphDotSmall + " ",
	FieldAvatarPath:      styles.GlyphUser,
	FieldBackgroundImage: styles.GlyphHome,
	FieldTransparency:    styles.GlyphGear,
	FieldAccentColor:     styles.GlyphStar + " ",
}

// NewSettingsViewState creates a new settings view with text inputs for each field.
func NewSettingsViewState(serverURL, username, displayName, pronouns, statusText, avatarPath, bgImage, transparency, accentColor string) SettingsViewState {
	inputs := make([]textinput.Model, int(FieldCount))

	values := map[SettingsField]string{
		FieldServerURL:       serverURL,
		FieldUsername:         username,
		FieldDisplayName:     displayName,
		FieldPronouns:        pronouns,
		FieldStatusText:      statusText,
		FieldAvatarPath:      avatarPath,
		FieldBackgroundImage: bgImage,
		FieldTransparency:    transparency,
		FieldAccentColor:     accentColor,
	}

	placeholders := map[SettingsField]string{
		FieldServerURL:       "http://localhost:8080",
		FieldUsername:         "your_username",
		FieldDisplayName:     "Your Name",
		FieldPronouns:        "they/them",
		FieldStatusText:      "Searching the web...",
		FieldAvatarPath:      "/path/to/avatar.png",
		FieldBackgroundImage: "/path/to/background.jpg",
		FieldTransparency:    "0.3",
		FieldAccentColor:     "#6c5ce7",
	}

	for i := 0; i < int(FieldCount); i++ {
		ti := textinput.New()
		ti.CharLimit = 256
		ti.Width = 40
		ti.PromptStyle = lipgloss.NewStyle().Foreground(styles.AccentPrimary)
		ti.TextStyle = lipgloss.NewStyle().Foreground(styles.TextBright)
		ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(styles.TextDim)
		ti.Prompt = "  "

		field := SettingsField(i)
		ti.Placeholder = placeholders[field]
		ti.SetValue(values[field])

		inputs[i] = ti
	}

	// Focus the first field
	inputs[0].Focus()

	return SettingsViewState{
		Inputs:      inputs,
		ActiveField: FieldServerURL,
	}
}

// RenderSettingsView renders the settings panel.
func RenderSettingsView(state SettingsViewState, width, height int) string {
	panelWidth := 64
	if width < panelWidth+10 {
		panelWidth = width - 10
	}
	if panelWidth < 40 {
		panelWidth = 40
	}

	// Title
	title := lipgloss.NewStyle().
		Foreground(styles.AccentGlow).
		Bold(true).
		MarginBottom(1).
		Render(styles.GlyphGear + " Settings")

	// Section headers and fields
	sections := []struct {
		Header string
		Fields []SettingsField
	}{
		{
			Header: "Connection",
			Fields: []SettingsField{FieldServerURL},
		},
		{
			Header: "Profile",
			Fields: []SettingsField{FieldUsername, FieldDisplayName, FieldPronouns, FieldStatusText},
		},
		{
			Header: "Appearance",
			Fields: []SettingsField{FieldAvatarPath, FieldBackgroundImage, FieldTransparency, FieldAccentColor},
		},
	}

	var content strings.Builder
	content.WriteString(title + "\n\n")

	for _, section := range sections {
		sectionHeader := lipgloss.NewStyle().
			Foreground(styles.TextMuted).
			Bold(true).
			Render(section.Header)
		content.WriteString(sectionHeader + "\n")
		content.WriteString(styles.Divider(panelWidth-8) + "\n")

		for _, field := range section.Fields {
			idx := int(field)
			icon := FieldIcons[field]
			label := FieldLabels[field]

			// Active field indicator
			indicator := "  "
			labelStyle := styles.Muted
			if field == state.ActiveField {
				indicator = lipgloss.NewStyle().
					Foreground(styles.AccentPrimary).
					Render("▸ ")
				labelStyle = lipgloss.NewStyle().Foreground(styles.TextBright)
			}

			fieldLabel := indicator + labelStyle.Render(icon+label)
			fieldInput := state.Inputs[idx].View()

			content.WriteString(fieldLabel + "\n")
			content.WriteString("    " + fieldInput + "\n\n")
		}
	}

	// Save status
	if state.Saved {
		content.WriteString(
			lipgloss.NewStyle().
				Foreground(styles.StatusOnline).
				Render("  "+styles.GlyphCheck+" Settings saved!") + "\n")
	}
	if state.SaveError != "" {
		content.WriteString(
			lipgloss.NewStyle().
				Foreground(styles.StatusError).
				Render("  "+styles.GlyphCross+" "+state.SaveError) + "\n")
	}

	// Key hints
	hints := styles.Dim.Render(
		fmt.Sprintf("  Tab / Shift+Tab  navigate  •  Ctrl+S  save  •  Esc  back"),
	)
	content.WriteString("\n" + hints)

	// Wrap in panel
	card := styles.PanelFloat.
		Width(panelWidth).
		Render(content.String())

	return lipgloss.Place(width, height,
		lipgloss.Center, lipgloss.Center,
		card,
		lipgloss.WithWhitespaceBackground(styles.BgDeep),
	)
}

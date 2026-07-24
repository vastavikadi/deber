package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vastavikadi/deber/tui/components"
	"github.com/vastavikadi/deber/tui/styles"
	"github.com/vastavikadi/deber/tui/views"
)

// Messages 

// searchResultMsg carries search results back from the API.
type searchResultMsg struct {
	response *SearchResponse
	err      error
}

// healthResultMsg carries health check results.
type healthResultMsg struct {
	response *HealthResponse
	err      error
}

// statsResultMsg carries stats results.
type statsResultMsg struct {
	response *StatsResponse
	err      error
}

// App Model

// AppModel is the root Bubble Tea model for the Deber TUI.
type AppModel struct {
	// Config & API
	config    UserConfig
	apiClient *APIClient

	// Dimensions
	width  int
	height int

	// Current view
	activeView components.SidebarView
	prevView   components.SidebarView

	// View states
	searchState   views.SearchViewState
	settingsState views.SettingsViewState

	// Server status
	serverStatus string // "online", "offline", "degraded"
	totalPages   int

	// Background image cache
	bgRendered string
	bgLoaded   bool

	// First launch splash
	showSplash bool
}

// NewAppModel creates the initial app model.
func NewAppModel(cfg UserConfig) AppModel {
	searchState := views.NewSearchViewState()
	searchState.Limit = cfg.DefaultLimit
	searchState.Input.Focus()

	settingsState := views.NewSettingsViewState(
		cfg.ServerURL,
		cfg.Username,
		cfg.DisplayName,
		cfg.Pronouns,
		cfg.StatusText,
		cfg.AvatarPath,
		cfg.BackgroundImage,
		fmt.Sprintf("%.1f", cfg.Transparency),
		cfg.AccentColor,
	)

	return AppModel{
		config:        cfg,
		apiClient:     NewAPIClient(cfg.ServerURL),
		activeView:    components.ViewSearch,
		searchState:   searchState,
		settingsState: settingsState,
		serverStatus:  "offline",
		showSplash:    true,
	}
}

// Init performs initial setup commands.
func (m AppModel) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		m.checkHealth(),
		m.fetchStats(),
	)
}

// Update

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.bgLoaded = false // re-render background on resize
		return m, nil

	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case searchResultMsg:
		return m.handleSearchResult(msg), nil

	case healthResultMsg:
		if msg.err == nil && msg.response != nil {
			m.serverStatus = msg.response.Status
		} else {
			m.serverStatus = "offline"
		}
		return m, nil

	case statsResultMsg:
		if msg.err == nil && msg.response != nil {
			m.totalPages = msg.response.TotalPages
		}
		return m, nil
	}

	// Forward to active view's text input
	switch m.activeView {
	case components.ViewSearch:
		var cmd tea.Cmd
		m.searchState.Input, cmd = m.searchState.Input.Update(msg)
		cmds = append(cmds, cmd)
	case components.ViewSettings:
		idx := int(m.settingsState.ActiveField)
		var cmd tea.Cmd
		m.settingsState.Inputs[idx], cmd = m.settingsState.Inputs[idx].Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// handleKeyPress dispatches key presses.
func (m AppModel) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global keys (work in any view)
	switch key {
	case "ctrl+c":
		return m, tea.Quit
	case "q":
		// Only quit if we're not in a text input
		if m.activeView != components.ViewSearch || !m.searchState.Input.Focused() {
			if m.activeView != components.ViewSettings {
				return m, tea.Quit
			}
		}
	case "ctrl+p":
		if m.activeView == components.ViewProfile {
			m.activeView = m.prevView
		} else {
			m.prevView = m.activeView
			m.activeView = components.ViewProfile
		}
		return m, nil
	case "ctrl+semicolon", "ctrl+,":
		if m.activeView == components.ViewSettings {
			m.activeView = m.prevView
		} else {
			m.prevView = m.activeView
			m.activeView = components.ViewSettings
			// Focus first settings input
			m.settingsState.Inputs[int(m.settingsState.ActiveField)].Focus()
		}
		return m, nil
	}

	// Dismiss splash on any key
	if m.showSplash {
		m.showSplash = false
		m.searchState.Input.Focus()
		return m, nil
	}

	// View-specific keys
	switch m.activeView {
	case components.ViewSearch:
		return m.handleSearchKeys(msg)
	case components.ViewProfile:
		return m.handleProfileKeys(msg)
	case components.ViewSettings:
		return m.handleSettingsKeys(msg)
	}

	return m, nil
}

// handleSearchKeys handles keys in the search view.
func (m AppModel) handleSearchKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "/":
		if !m.searchState.Input.Focused() {
			m.searchState.Input.Focus()
			return m, nil
		}
	case "enter":
		if m.searchState.Input.Focused() {
			query := strings.TrimSpace(m.searchState.Input.Value())
			if query != "" {
				m.searchState.Query = query
				m.searchState.Page = 1
				m.searchState.Loading = true
				m.searchState.ErrorMsg = ""
				m.searchState.HasSearched = true
				m.searchState.Input.Blur()
				return m, m.performSearch(query, 1)
			}
		}
	case "esc":
		if m.searchState.Input.Focused() {
			m.searchState.Input.Blur()
		}
		return m, nil
	case "up", "k":
		if !m.searchState.Input.Focused() && m.searchState.SelectedIndex > 0 {
			m.searchState.SelectedIndex--
		}
		return m, nil
	case "down", "j":
		if !m.searchState.Input.Focused() && m.searchState.SelectedIndex < len(m.searchState.Results)-1 {
			m.searchState.SelectedIndex++
		}
		return m, nil
	case "n":
		if !m.searchState.Input.Focused() && m.searchState.HasSearched {
			totalPages := (m.searchState.TotalHits + m.searchState.Limit - 1) / m.searchState.Limit
			if m.searchState.Page < totalPages {
				m.searchState.Page++
				m.searchState.Loading = true
				m.searchState.SelectedIndex = 0
				return m, m.performSearch(m.searchState.Query, m.searchState.Page)
			}
		}
		return m, nil
	case "p":
		if !m.searchState.Input.Focused() && m.searchState.Page > 1 {
			m.searchState.Page--
			m.searchState.Loading = true
			m.searchState.SelectedIndex = 0
			return m, m.performSearch(m.searchState.Query, m.searchState.Page)
		}
		return m, nil
	}

	// Forward to text input
	var cmd tea.Cmd
	m.searchState.Input, cmd = m.searchState.Input.Update(msg)
	return m, cmd
}

// handleProfileKeys handles keys in the profile view.
func (m AppModel) handleProfileKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.activeView = m.prevView
		if m.activeView == components.ViewSearch {
			m.searchState.Input.Focus()
		}
	}
	return m, nil
}

// handleSettingsKeys handles keys in the settings view.
func (m AppModel) handleSettingsKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "esc":
		m.activeView = m.prevView
		if m.activeView == components.ViewSearch {
			m.searchState.Input.Focus()
		}
		// Blur all settings inputs
		for i := range m.settingsState.Inputs {
			m.settingsState.Inputs[i].Blur()
		}
		return m, nil

	case "tab", "down":
		// Move to next field
		m.settingsState.Inputs[int(m.settingsState.ActiveField)].Blur()
		m.settingsState.ActiveField = (m.settingsState.ActiveField + 1) % views.FieldCount
		m.settingsState.Inputs[int(m.settingsState.ActiveField)].Focus()
		return m, nil

	case "shift+tab", "up":
		// Move to prev field
		m.settingsState.Inputs[int(m.settingsState.ActiveField)].Blur()
		m.settingsState.ActiveField = (m.settingsState.ActiveField - 1 + views.FieldCount) % views.FieldCount
		m.settingsState.Inputs[int(m.settingsState.ActiveField)].Focus()
		return m, nil

	case "ctrl+s":
		// Save settings
		m.applySettings()
		if err := SaveConfig(m.config); err != nil {
			m.settingsState.SaveError = err.Error()
			m.settingsState.Saved = false
		} else {
			m.settingsState.Saved = true
			m.settingsState.SaveError = ""
		}
		return m, nil
	}

	// Forward to active input
	idx := int(m.settingsState.ActiveField)
	var cmd tea.Cmd
	m.settingsState.Inputs[idx], cmd = m.settingsState.Inputs[idx].Update(msg)
	return m, cmd
}

// applySettings reads the text inputs and updates the config.
func (m *AppModel) applySettings() {
	m.config.ServerURL = m.settingsState.Inputs[int(views.FieldServerURL)].Value()
	m.config.Username = m.settingsState.Inputs[int(views.FieldUsername)].Value()
	m.config.DisplayName = m.settingsState.Inputs[int(views.FieldDisplayName)].Value()
	m.config.Pronouns = m.settingsState.Inputs[int(views.FieldPronouns)].Value()
	m.config.StatusText = m.settingsState.Inputs[int(views.FieldStatusText)].Value()
	m.config.AvatarPath = m.settingsState.Inputs[int(views.FieldAvatarPath)].Value()
	m.config.BackgroundImage = m.settingsState.Inputs[int(views.FieldBackgroundImage)].Value()

	// Parse transparency
	var t float64
	if _, err := fmt.Sscanf(m.settingsState.Inputs[int(views.FieldTransparency)].Value(), "%f", &t); err == nil {
		if t >= 0 && t <= 1 {
			m.config.Transparency = t
		}
	}

	m.config.AccentColor = m.settingsState.Inputs[int(views.FieldAccentColor)].Value()

	// Update API client
	m.apiClient.SetBaseURL(m.config.ServerURL)

	// Reset background cache
	m.bgLoaded = false
}

// View

func (m AppModel) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	// Splash Screen
	if m.showSplash {
		return views.RenderSplash(m.width, m.height)
	}

	// Layout
	sidebarWidth := 22
	statusBarHeight := 1
	contentWidth := m.width - sidebarWidth - 2
	contentHeight := m.height - statusBarHeight - 2

	if contentWidth < 20 {
		contentWidth = 20
	}
	if contentHeight < 10 {
		contentHeight = 10
	}

	//  Sidebar
	sidebar := components.RenderSidebar(
		components.DefaultSidebarItems(),
		m.activeView,
		sidebarWidth,
		contentHeight,
	)

	// Content Area
	var content string
	switch m.activeView {
	case components.ViewSearch:
		content = views.RenderSearchView(m.searchState, contentWidth, contentHeight)
	case components.ViewProfile:
		content = views.RenderProfileView(views.ProfileData{
			DisplayName: m.config.DisplayName,
			Username:    m.config.Username,
			Pronouns:    m.config.Pronouns,
			StatusText:  m.config.StatusText,
			MemberSince: m.config.MemberSince,
			AvatarPath:  m.config.AvatarPath,
			AccentColor: m.config.AccentColor,
			ServerURL:   m.config.ServerURL,
			TotalPages:  m.totalPages,
		}, contentWidth, contentHeight)
	case components.ViewSettings:
		content = views.RenderSettingsView(m.settingsState, contentWidth, contentHeight)
	}

	// Wrap content in a panel
	contentPanel := styles.PanelBase.
		Width(contentWidth).
		Height(contentHeight).
		Render(content)

	// main Layout (sidebar + content)
	mainRow := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, contentPanel)

	// Status Bar
	statusBar := components.RenderStatusBar(components.StatusBarData{
		ServerStatus: m.serverStatus,
		ServerURL:    m.config.ServerURL,
		TotalPages:   m.totalPages,
		QueryTime:    m.searchState.TimeTaken,
		View:         viewName(m.activeView),
	}, m.width)

	// Background Layer 
	fullView := lipgloss.JoinVertical(lipgloss.Left, mainRow, statusBar)

	// If background image is set, composite it
	if m.config.BackgroundImage != "" {
		fullView = m.compositeBackground(fullView)
	}

	return fullView
}

// compositeBackground renders the content over a dimmed background image.
func (m AppModel) compositeBackground(content string) string {
	// For terminal rendering, we simply apply a dimmed background style.
	// True image compositing would require sixel/kitty protocol support.
	// Instead, we use the background color with transparency simulation.
	opacity := 1.0 - m.config.Transparency
	if opacity < 0 {
		opacity = 0
	}
	if opacity > 1 {
		opacity = 1
	}

	// Blend the deep background color toward black based on transparency
	r := int(float64(0x0e) * opacity)
	g := int(float64(0x0e) * opacity)
	b := int(float64(0x12) * opacity)

	bg := lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b))
	return lipgloss.NewStyle().Background(bg).Render(content)
}




// viewName returns a display name for the active view.
func viewName(v components.SidebarView) string {
	switch v {
	case components.ViewSearch:
		return "Search"
	case components.ViewProfile:
		return "Profile"
	case components.ViewSettings:
		return "Settings"
	}
	return "Unknown"
}

// Commands

// performSearch creates a command that searches the API.
func (m AppModel) performSearch(query string, page int) tea.Cmd {
	return func() tea.Msg {
		resp, err := m.apiClient.Search(query, page, m.searchState.Limit)
		return searchResultMsg{response: resp, err: err}
	}
}

// handleSearchResult processes the search result message.
func (m AppModel) handleSearchResult(msg searchResultMsg) AppModel {
	m.searchState.Loading = false

	if msg.err != nil {
		m.searchState.ErrorMsg = msg.err.Error()
		m.searchState.Results = nil
		return m
	}

	resp := msg.response
	m.searchState.TotalHits = resp.TotalHits
	m.searchState.TimeTaken = resp.TimeTaken
	m.searchState.SelectedIndex = 0

	results := make([]components.SearchResultData, len(resp.Results))
	for i, r := range resp.Results {
		results[i] = components.SearchResultData{
			URL:           r.URL,
			Title:         r.Title,
			Description:   r.Description,
			Snippet:       r.Snippet,
			Score:         r.Score,
			SparseScore:   r.SparseScore,
			SemanticScore: r.SemanticScore,
			PageRank:      r.PageRank,
			Language:      r.Language,
			LastCrawled:   r.LastCrawled,
			ShowScores:    m.config.ShowScores,
		}
	}
	m.searchState.Results = results
	return m
}

// checkHealth creates a command that checks the API health.
func (m AppModel) checkHealth() tea.Cmd {
	return func() tea.Msg {
		resp, err := m.apiClient.Health()
		return healthResultMsg{response: resp, err: err}
	}
}

// fetchStats creates a command that fetches index stats.
func (m AppModel) fetchStats() tea.Cmd {
	return func() tea.Msg {
		resp, err := m.apiClient.Stats()
		return statsResultMsg{response: resp, err: err}
	}
}

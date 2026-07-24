package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configDirName = ".deber"
const configFileName = "config.json"

// UserConfig holds all user-customizable settings for the TUI.
type UserConfig struct {
	// Server connection
	ServerURL string `json:"server_url"`

	// User profile (Discord-inspired)
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Pronouns    string `json:"pronouns"`
	StatusText  string `json:"status_text"`
	MemberSince string `json:"member_since"`

	// Appearance
	AvatarPath      string  `json:"avatar_path"`
	BackgroundImage string  `json:"background_image"`
	Transparency    float64 `json:"transparency"` // 0.0 (opaque) to 1.0 (fully transparent)
	AccentColor     string  `json:"accent_color"`
	Theme           string  `json:"theme"` // "dark", "midnight", "abyss"

	// Search preferences
	DefaultLimit int  `json:"default_limit"`
	ShowScores   bool `json:"show_scores"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() UserConfig {
	return UserConfig{
		ServerURL:    "http://localhost:8080",
		Username:     "user",
		DisplayName:  "Deber User",
		Pronouns:     "",
		StatusText:   "Searching the web...",
		MemberSince:  "",
		AvatarPath:   "",
		BackgroundImage: "",
		Transparency: 0.3,
		AccentColor:  "#6c5ce7",
		Theme:        "dark",
		DefaultLimit: 10,
		ShowScores:   true,
	}
}

// configDir returns the path to the config directory.
func configDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, configDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// configPath returns the full path to the config file.
func configPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFileName), nil
}

// LoadConfig reads the config from disk or returns defaults.
func LoadConfig() UserConfig {
	path, err := configPath()
	if err != nil {
		return DefaultConfig()
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultConfig()
	}

	var cfg UserConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig()
	}

	// Apply defaults for any zero-value fields
	defaults := DefaultConfig()
	if cfg.ServerURL == "" {
		cfg.ServerURL = defaults.ServerURL
	}
	if cfg.Username == "" {
		cfg.Username = defaults.Username
	}
	if cfg.DisplayName == "" {
		cfg.DisplayName = defaults.DisplayName
	}
	if cfg.DefaultLimit <= 0 {
		cfg.DefaultLimit = defaults.DefaultLimit
	}
	if cfg.Theme == "" {
		cfg.Theme = defaults.Theme
	}

	return cfg
}

// SaveConfig writes the config to disk.
func SaveConfig(cfg UserConfig) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}

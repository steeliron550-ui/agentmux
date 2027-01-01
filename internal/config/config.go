package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const DefaultConfigRelPath = ".config/agentmux/config.toml"

type Config struct {
	ListenAddr           string `toml:"listen_addr"`
	AuthToken            string `toml:"auth_token"`
	DataDir              string `toml:"data_dir"`
	AgentsViewURL        string `toml:"agentsview_url"`
	AgentsViewPublicURL  string `toml:"agentsview_public_url"`
	AgentsViewConfigPath string `toml:"agentsview_config_path"`
	ProjectsTOMLPath     string `toml:"projects_toml_path"`
	AGYMainDir           string `toml:"agy_main_dir"`
	AGYProfilesDir       string `toml:"agy_profiles_dir"`
	TmuxSocket           string `toml:"tmux_socket"`

	// Runtime-only fields (never serialized to agentmux config.toml)
	AVAuthToken string `toml:"-"`
	ConfigPath  string `toml:"-"`
}

func DefaultConfig() Config {
	return Config{
		ListenAddr:           "127.0.0.1:22180",
		AuthToken:            "",
		DataDir:              "~/.local/share/agentmux",
		AgentsViewURL:        "http://127.0.0.1:22000",
		AgentsViewPublicURL:  "https://av.whrpc",
		AgentsViewConfigPath: "~/.agentsview/config.toml",
		ProjectsTOMLPath:     "~/.cc/projects.toml",
		AGYMainDir:           "~/.gemini/antigravity-cli",
		AGYProfilesDir:       "~/.local/share/agy-profiles",
		TmuxSocket:           "",
	}
}

func DefaultConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}
	return filepath.Join(home, DefaultConfigRelPath), nil
}

// ExpandPath expands a leading "~" or "~/" using the current user's home directory.
func ExpandPath(p string) string {
	if p == "" {
		return ""
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return p
		}
		if p == "~" {
			return home
		}
		return filepath.Join(home, p[2:])
	}
	return p
}

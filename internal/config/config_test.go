package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsAndEnvOverrides(t *testing.T) {
	tmp := t.TempDir()
	avCfg := filepath.Join(tmp, "av.toml")
	if err := os.WriteFile(avCfg, []byte(`auth_token = "av-secret-token"`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfgPath := filepath.Join(tmp, "config.toml")
	if err := os.WriteFile(cfgPath, []byte(`listen_addr = "127.0.0.1:22999"`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("AGENTMUX_LISTEN_ADDR", "127.0.0.1:23000")
	t.Setenv("AGENTMUX_AGENTSVIEW_CONFIG_PATH", avCfg)
	t.Setenv("AGENTMUX_TMUX_SOCKET", "custom-sock")

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ListenAddr != "127.0.0.1:23000" {
		t.Errorf("ListenAddr = %q, want 127.0.0.1:23000", cfg.ListenAddr)
	}
	if cfg.AVAuthToken != "av-secret-token" {
		t.Errorf("AVAuthToken = %q, want av-secret-token", cfg.AVAuthToken)
	}
	if cfg.TmuxSocket != "custom-sock" {
		t.Errorf("TmuxSocket = %q, want custom-sock", cfg.TmuxSocket)
	}

	// AGENTMUX_AV_TOKEN overrides file
	t.Setenv("AGENTMUX_AV_TOKEN", "override-av-token")
	cfg2, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load() with AV token override error = %v", err)
	}
	if cfg2.AVAuthToken != "override-av-token" {
		t.Errorf("AVAuthToken = %q, want override-av-token", cfg2.AVAuthToken)
	}
}

func TestExpandPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	if got := ExpandPath("~/foo/bar"); got != filepath.Join(home, "foo/bar") {
		t.Errorf("ExpandPath(~/foo/bar) = %q", got)
	}
	if got := ExpandPath("~"); got != home {
		t.Errorf("ExpandPath(~) = %q", got)
	}
	if got := ExpandPath("/abs/path"); got != "/abs/path" {
		t.Errorf("ExpandPath(/abs/path) = %q", got)
	}
}

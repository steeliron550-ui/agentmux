package tree

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/steeliron550-ui/agentmux/internal/agentsview"
	"github.com/steeliron550-ui/agentmux/internal/provider"
	"github.com/steeliron550-ui/agentmux/internal/tmux"
)

type mockTmux struct {
	sessions []tmux.Session
	panes    []tmux.Pane
}

func (m *mockTmux) ListSessions(context.Context) ([]tmux.Session, error) { return m.sessions, nil }
func (m *mockTmux) ListPanes(context.Context) ([]tmux.Pane, error)       { return m.panes, nil }
func (m *mockTmux) NewSession(context.Context, tmux.NewSessionOpts) (tmux.Session, error) {
	return tmux.Session{}, nil
}
func (m *mockTmux) RenameSession(context.Context, string, string) error      { return nil }
func (m *mockTmux) KillSession(context.Context, string) error                { return nil }
func (m *mockTmux) SendKeysLiteral(context.Context, string, string) error    { return nil }
func (m *mockTmux) SendKeys(context.Context, string, ...string) error        { return nil }
func (m *mockTmux) CapturePane(context.Context, string, int) (string, error) { return "", nil }
func (m *mockTmux) SetOption(context.Context, string, string, string) error  { return nil }
func (m *mockTmux) Bin() string                                              { return "tmux" }
func (m *mockTmux) Socket() string                                           { return "" }

type mockAV struct {
	sessions      map[string]agentsview.Session
	continuations []agentsview.Continuation
	putFn         func(sessionID, prevID string) error
}

func (m *mockAV) GetSessionsByIDs(_ context.Context, ids []string) ([]agentsview.Session, error) {
	var out []agentsview.Session
	for _, id := range ids {
		if s, ok := m.sessions[id]; ok {
			out = append(out, s)
		}
	}
	return out, nil
}
func (m *mockAV) GetSession(_ context.Context, id string) (*agentsview.Session, error) {
	s, ok := m.sessions[id]
	if !ok {
		return nil, &agentsview.APIError{StatusCode: 404, Message: "not found"}
	}
	return &s, nil
}
func (m *mockAV) GetContinuations(context.Context) ([]agentsview.Continuation, error) {
	return m.continuations, nil
}
func (m *mockAV) PutContinuation(_ context.Context, sid, prev string) error {
	if m.putFn != nil {
		return m.putFn(sid, prev)
	}
	return nil
}
func (m *mockAV) DeleteContinuation(context.Context, string) error { return nil }
func (m *mockAV) InvalidateCache()                                 {}

func makeTestAGYRegistry(t *testing.T, pidCID map[int]string) *provider.Registry {
	t.Helper()
	tmp := t.TempDir()
	mainDir := filepath.Join(tmp, ".gemini", "antigravity-cli")
	procRoot := filepath.Join(tmp, "proc")
	if err := os.MkdirAll(filepath.Join(mainDir, "presence"), 0o755); err != nil {
		t.Fatal(err)
	}
	for pid, cid := range pidCID {
		pidDir := filepath.Join(procRoot, fmt.Sprintf("%d", pid))
		_ = os.MkdirAll(filepath.Join(pidDir, "task", fmt.Sprintf("%d", pid)), 0o755)
		_ = os.MkdirAll(filepath.Join(pidDir, "fd"), 0o755)
		_ = os.WriteFile(filepath.Join(pidDir, "comm"), []byte("agy\n"), 0o644)
		_ = os.WriteFile(filepath.Join(pidDir, "cmdline"), []byte("agy\x00"), 0o644)
		if cid != "" {
			_ = os.Symlink(filepath.Join(mainDir, "presence", cid+".lock"), filepath.Join(pidDir, "fd", "10"))
		}
	}
	agy := provider.NewAGYProvider(provider.AGYOptions{
		MainDir:     mainDir,
		ProfilesDir: filepath.Join(tmp, "profiles"),
		BinDir:      filepath.Join(tmp, "bin"),
		ProcRoot:    procRoot,
	})
	return provider.NewRegistry(agy, provider.NewClaudeProvider(procRoot))
}

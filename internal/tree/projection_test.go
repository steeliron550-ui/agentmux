package tree

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/steeliron550-ui/agentmux/internal/agentsview"
	"github.com/steeliron550-ui/agentmux/internal/config"
	"github.com/steeliron550-ui/agentmux/internal/provider"
	"github.com/steeliron550-ui/agentmux/internal/state"
	"github.com/steeliron550-ui/agentmux/internal/store"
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
func (m *mockTmux) RenameSession(context.Context, string, string) error     { return nil }
func (m *mockTmux) KillSession(context.Context, string) error               { return nil }
func (m *mockTmux) SendKeysLiteral(context.Context, string, string) error   { return nil }
func (m *mockTmux) SendKeys(context.Context, string, ...string) error       { return nil }
func (m *mockTmux) CapturePane(context.Context, string, int) (string, error) { return "", nil }
func (m *mockTmux) SetOption(context.Context, string, string, string) error { return nil }
func (m *mockTmux) Bin() string                                             { return "tmux" }
func (m *mockTmux) Socket() string                                          { return "" }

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

func TestProjectionSkeletonPruningOrphansPendingAndCollapsed(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	// Chain in AV:
	// root -> mid -> liveChild ($10, cid-live)
	// root -> deadBranch -> deadLeaf (must be pruned!)
	av := &mockAV{
		sessions: map[string]agentsview.Session{
			"antigravity-cli:root": {
				ID:          "antigravity-cli:root",
				Agent:       "antigravity-cli",
				DisplayName: "Root Task",
				Project:     "todolist",
				StartedAt:   "2026-12-01T00:00:00Z",
			},
			"antigravity-cli:mid": {
				ID:              "antigravity-cli:mid",
				Agent:           "antigravity-cli",
				DisplayName:     "Mid Skeleton",
				ParentSessionID: "antigravity-cli:root",
				StartedAt:       "2026-12-02T00:00:00Z",
			},
			"antigravity-cli:live": {
				ID:          "antigravity-cli:live",
				Agent:       "antigravity-cli",
				DisplayName: "Active Child",
				StartedAt:   "2026-12-03T00:00:00Z",
			},
			"antigravity-cli:dead1": {
				ID:              "antigravity-cli:dead1",
				Agent:           "antigravity-cli",
				DisplayName:     "Dead Branch",
				ParentSessionID: "antigravity-cli:root",
			},
		},
		continuations: []agentsview.Continuation{
			{SessionID: "antigravity-cli:live", PreviousSessionID: "antigravity-cli:mid"},
		},
	}

	reg := makeTestAGYRegistry(t, map[int]string{
		101: "live",
	})

	tm := &mockTmux{
		sessions: []tmux.Session{
			{ID: "$10", Name: "todolist-10", CreatedAt: 1000, CCProject: "todolist"},
			{ID: "$40", Name: "orphan-shell", CreatedAt: 1004},
		},
		panes: []tmux.Pane{
			{SessionID: "$10", WindowID: "@1", WindowActive: true, PaneID: "%10", PaneActive: true, Command: "agy", PID: 101},
			{SessionID: "$40", WindowID: "@5", WindowActive: true, PaneID: "%40", PaneActive: true, Command: "zsh", PID: 401},
		},
	}

	sm := state.NewMachine(st)
	builder := NewBuilder(tm, av, st, reg, &config.ProjectRegistry{}, sm)
	res, err := builder.Build(ctx, true)
	if err != nil {
		t.Fatalf("Build error = %v", err)
	}

	// Roots should have:
	// 1. orphan-shell (live shell)
	// 2. antigravity-cli:root (ghost) -> antigravity-cli:mid (ghost, NO compression) -> [Active Child (live)]
	if len(res.Tree.Roots) != 2 {
		t.Fatalf("len(Roots) = %d, want 2: %+v", len(res.Tree.Roots), res.Tree.Roots)
	}

	var rootNode, orphanNode *TreeNode
	for _, r := range res.Tree.Roots {
		switch r.AVSessionID {
		case "antigravity-cli:root":
			rootNode = r
		default:
			if r.TmuxSessionID == "$40" {
				orphanNode = r
			}
		}
	}

	if rootNode == nil || rootNode.Kind != "ghost" {
		t.Fatalf("expected ghost rootNode, got %+v", rootNode)
	}
	// Dead branch must be pruned: rootNode has only 1 child (mid)
	if len(rootNode.Children) != 1 || rootNode.Children[0].AVSessionID != "antigravity-cli:mid" {
		t.Fatalf("expected only mid child under root (dead branch pruned), got %+v", rootNode.Children)
	}
	mid := rootNode.Children[0]
	if mid.Kind != "ghost" || len(mid.Children) != 1 {
		t.Fatalf("expected ghost mid with 1 live child (Active Child), got %+v", mid)
	}

	if orphanNode == nil || orphanNode.AgentType != "shell" {
		t.Fatalf("expected orphan shell root, got %+v", orphanNode)
	}
}

func TestNaturalLessAndDuplicateAVSession(t *testing.T) {
	if !NaturalLess("todolist-2", "todolist-10") {
		t.Errorf("expected todolist-2 < todolist-10")
	}
	if NaturalLess("todolist-10", "todolist-2") {
		t.Errorf("expected todolist-10 > todolist-2")
	}

	ctx := context.Background()
	reg := makeTestAGYRegistry(t, map[int]string{101: "dup", 102: "dup"})
	tm := &mockTmux{
		sessions: []tmux.Session{
			{ID: "$1", Name: "s1", CreatedAt: 100},
			{ID: "$2", Name: "s2", CreatedAt: 200},
		},
		panes: []tmux.Pane{
			{SessionID: "$1", WindowID: "@1", WindowActive: true, PaneID: "%1", PaneActive: true, Command: "agy", PID: 101},
			{SessionID: "$2", WindowID: "@2", WindowActive: true, PaneID: "%2", PaneActive: true, Command: "agy", PID: 102},
		},
	}
	av := &mockAV{
		sessions: map[string]agentsview.Session{
			"antigravity-cli:dup": {ID: "antigravity-cli:dup", Agent: "antigravity-cli", DisplayName: "Shared"},
		},
	}
	b := NewBuilder(tm, av, nil, reg, &config.ProjectRegistry{}, nil)
	res, err := b.Build(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tree.Roots) != 2 {
		t.Fatalf("expected both duplicate live sessions preserved, got %d", len(res.Tree.Roots))
	}
	if res.Tree.Roots[0].NodeKey == res.Tree.Roots[1].NodeKey {
		t.Fatalf("duplicate sessions must have distinct node_key values: %+v", res.Tree.Roots)
	}
}

func TestMultiPaneBellAggregationAndAgentPaneSelection(t *testing.T) {
	ctx := context.Background()
	reg := makeTestAGYRegistry(t, map[int]string{
		101: "cid-pane-agent",
	})
	tm := &mockTmux{
		sessions: []tmux.Session{
			{ID: "$50", Name: "multi-1", CreatedAt: 500},
		},
		panes: []tmux.Pane{
			// Active window/pane running zsh
			{SessionID: "$50", WindowID: "@1", WindowActive: true, WindowBellFlag: false, PaneID: "%1", PaneActive: true, Command: "zsh", PID: 100, CWD: "/tmp"},
			// Background window/pane running agy with bell flag set
			{SessionID: "$50", WindowID: "@2", WindowActive: false, WindowBellFlag: true, PaneID: "%2", PaneActive: true, Command: "agy", PID: 101, CWD: "/tmp"},
		},
	}

	b := NewBuilder(tm, nil, nil, reg, &config.ProjectRegistry{}, nil)
	res, err := b.Build(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tree.Roots) != 1 {
		t.Fatalf("expected 1 root, got %d", len(res.Tree.Roots))
	}
	root := res.Tree.Roots[0]
	if root.AgentPaneID != "%2" || root.AgentType != "agy" {
		t.Errorf("expected background agent pane %%2 selected over active shell %%1, got pane=%q type=%q", root.AgentPaneID, root.AgentType)
	}
	if len(res.LiveSessions) != 1 || !res.LiveSessions[0].BellFlag {
		t.Errorf("expected BellFlag=true aggregated across windows, got %+v", res.LiveSessions)
	}
}

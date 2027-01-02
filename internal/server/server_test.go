package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/steeliron550-ui/agentmux/internal/provider"
	"github.com/steeliron550-ui/agentmux/internal/state"
	"github.com/steeliron550-ui/agentmux/internal/store"
	"github.com/steeliron550-ui/agentmux/internal/tmux"
	"github.com/steeliron550-ui/agentmux/internal/webui"
)

type mockTmux struct {
	mu       sync.Mutex
	nextID   int
	sessions []tmux.Session
	panes    []tmux.Pane
	captures map[string]string

	newCalls    []tmux.NewSessionOpts
	renameCalls [][2]string
	killCalls   []string
	sendLiteral [][2]string
}

func newMockTmux() *mockTmux {
	return &mockTmux{
		nextID:   200,
		captures: make(map[string]string),
	}
}

func (m *mockTmux) Bin() string    { return "tmux" }
func (m *mockTmux) Socket() string { return "" }

func (m *mockTmux) ListSessions(_ context.Context) ([]tmux.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]tmux.Session(nil), m.sessions...), nil
}

func (m *mockTmux) ListPanes(_ context.Context) ([]tmux.Pane, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]tmux.Pane(nil), m.panes...), nil
}

func (m *mockTmux) NewSession(_ context.Context, opts tmux.NewSessionOpts) (tmux.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	id := fmt.Sprintf("$%d", m.nextID)
	paneID := fmt.Sprintf("%%%d", m.nextID+100)
	s := tmux.Session{
		ID:         id,
		Name:       opts.Name,
		CreatedAt:  1700000000 + int64(m.nextID),
		ActivityAt: 1700000000 + int64(m.nextID),
		CCProject:  opts.CCProject,
	}
	m.sessions = append(m.sessions, s)
	m.panes = append(m.panes, tmux.Pane{
		SessionID:    id,
		WindowID:     "@1",
		WindowActive: true,
		PaneID:       paneID,
		PaneActive:   true,
		Command:      "zsh",
		PID:          0,
		CWD:          opts.CWD,
	})
	m.captures[paneID] = "❯ "
	m.newCalls = append(m.newCalls, opts)
	return s, nil
}

func (m *mockTmux) RenameSession(_ context.Context, tmuxID, newName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.renameCalls = append(m.renameCalls, [2]string{tmuxID, newName})
	for i := range m.sessions {
		if m.sessions[i].ID == tmuxID {
			m.sessions[i].Name = newName
		}
	}
	return nil
}

func (m *mockTmux) KillSession(_ context.Context, tmuxID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.killCalls = append(m.killCalls, tmuxID)
	kept := m.sessions[:0]
	for _, s := range m.sessions {
		if s.ID != tmuxID {
			kept = append(kept, s)
		}
	}
	m.sessions = kept
	return nil
}

func (m *mockTmux) SendKeysLiteral(_ context.Context, target, text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sendLiteral = append(m.sendLiteral, [2]string{target, text})
	return nil
}

func (m *mockTmux) SendKeys(_ context.Context, _ string, _ ...string) error { return nil }

func (m *mockTmux) CapturePane(_ context.Context, paneID string, _ int) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.captures[paneID], nil
}

func (m *mockTmux) SetOption(_ context.Context, _, _, _ string) error { return nil }

type testEnv struct {
	srv     *Server
	handler http.Handler
	st      *store.Store
	tmux    *mockTmux
	sm      *state.Machine
	dataDir string
	token   string
}

func setupTestEnv(t *testing.T) *testEnv {
	t.Helper()
	tmpDir := t.TempDir()
	st, err := store.Open(filepath.Join(tmpDir, "state.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	mt := newMockTmux()
	mt.sessions = []tmux.Session{
		{ID: "$10", Name: "agentmux-1", CreatedAt: 1700000010, ActivityAt: 1700000010, CCProject: "agentmux"},
	}
	mt.panes = []tmux.Pane{
		{SessionID: "$10", WindowID: "@1", WindowActive: true, PaneID: "%10", PaneActive: true, Command: "zsh", CWD: "/tmp/proj"},
	}

	reg := provider.NewRegistry(
		provider.NewAGYProvider(provider.AGYOptions{MainDir: tmpDir, ProfilesDir: tmpDir, BinDir: tmpDir, ProcRoot: tmpDir}),
		provider.NewClaudeProvider(tmpDir),
	)

	sm := state.NewMachine(st)

	const tok = "secret-test-token-123"
	srv := New(Deps{
		AuthToken:           tok,
		DataDir:             tmpDir,
		AgentsViewPublicURL: "https://av.whrpc",
		Store:               st,
		Tmux:                mt,
		Registry:            reg,
		StateMachine:        sm,
		WebUI:               webui.Handler(),
	})

	return &testEnv{
		srv:     srv,
		handler: srv.Handler(),
		st:      st,
		tmux:    mt,
		sm:      sm,
		dataDir: tmpDir,
		token:   tok,
	}
}

func doAuthReq(t *testing.T, h http.Handler, method, target, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, target, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAuthMiddleware_And_LoopbackHooks(t *testing.T) {
	env := setupTestEnv(t)

	// /api/health requires NO auth
	rec := doAuthReq(t, env.handler, http.MethodGet, "/api/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d, want 200", rec.Code)
	}

	// Protected routes return 401 without token or with bad token
	for _, path := range []string{"/api/auth/check", "/api/tree", "/api/preferences", "/api/events"} {
		r1 := doAuthReq(t, env.handler, http.MethodGet, path, "", nil)
		if r1.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s without token = %d, want 401", path, r1.Code)
		}
		r2 := doAuthReq(t, env.handler, http.MethodGet, path, "wrong-token", nil)
		if r2.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s with wrong token = %d, want 401", path, r2.Code)
		}
	}

	// Valid Bearer token works
	recAuth := doAuthReq(t, env.handler, http.MethodGet, "/api/auth/check", env.token, nil)
	if recAuth.Code != http.StatusOK {
		t.Fatalf("auth/check with valid token = %d, want 200", recAuth.Code)
	}

	// Unknown /api/ route returns JSON 404 (not SPA HTML) when authenticated
	rec404 := doAuthReq(t, env.handler, http.MethodGet, "/api/does-not-exist", env.token, nil)
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("unknown api route = %d, want 404", rec404.Code)
	}

	// Hooks loopback guard: non-loopback -> 403
	hookBody := `{"hookEventName":"PreInvocation","conversationId":"cid-1"}`
	reqRemote := httptest.NewRequest(http.MethodPost, "/api/hooks/agy", strings.NewReader(hookBody))
	reqRemote.RemoteAddr = "100.64.0.5:54321"
	recRemote := httptest.NewRecorder()
	env.handler.ServeHTTP(recRemote, reqRemote)
	if recRemote.Code != http.StatusForbidden {
		t.Fatalf("non-loopback hook = %d, want 403", recRemote.Code)
	}

	// Hooks loopback guard: X-Forwarded-For / X-Real-IP / Forwarded -> 403 even from 127.0.0.1
	for _, hdr := range []string{"X-Forwarded-For", "X-Real-IP", "Forwarded"} {
		reqFwd := httptest.NewRequest(http.MethodPost, "/api/hooks/agy", strings.NewReader(hookBody))
		reqFwd.RemoteAddr = "127.0.0.1:54321"
		reqFwd.Header.Set(hdr, "100.64.0.5")
		recFwd := httptest.NewRecorder()
		env.handler.ServeHTTP(recFwd, reqFwd)
		if recFwd.Code != http.StatusForbidden {
			t.Fatalf("hook with %s = %d, want 403", hdr, recFwd.Code)
		}
	}

	// Hooks from 127.0.0.1 or ::1 without forwarding headers -> 200 in <50ms
	for _, raddr := range []string{"127.0.0.1:54321", "[::1]:54321"} {
		reqOK := httptest.NewRequest(http.MethodPost, "/api/hooks/agy", strings.NewReader(hookBody))
		reqOK.RemoteAddr = raddr
		recOK := httptest.NewRecorder()
		start := time.Now()
		env.handler.ServeHTTP(recOK, reqOK)
		elapsed := time.Since(start)
		if recOK.Code != http.StatusOK {
			t.Fatalf("loopback hook (%s) = %d, want 200 (%s)", raddr, recOK.Code, recOK.Body.String())
		}
		if elapsed > 50*time.Millisecond {
			t.Fatalf("hook latency = %v, exceeded 50ms budget", elapsed)
		}
	}
}

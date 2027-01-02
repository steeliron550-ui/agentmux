package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/steeliron550-ui/agentmux/internal/provider"
	"github.com/steeliron550-ui/agentmux/internal/state"
	"github.com/steeliron550-ui/agentmux/internal/store"
	"github.com/steeliron550-ui/agentmux/internal/webui"
)

type testEnv struct {
	srv     *Server
	handler http.Handler
	st      *store.Store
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
		Registry:            reg,
		StateMachine:        sm,
		WebUI:               webui.Handler(),
	})

	return &testEnv{
		srv:     srv,
		handler: srv.Handler(),
		st:      st,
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

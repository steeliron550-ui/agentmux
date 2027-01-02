package pty

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	creackpty "github.com/creack/pty"
	"github.com/steeliron550-ui/agentmux/internal/tmux"
)

type fakeReadyInfo struct {
	Args []string `json:"args"`
	Term string   `json:"term"`
	Cols uint16   `json:"cols"`
	Rows uint16   `json:"rows"`
}

func TestFakeTmuxHelperProcess(t *testing.T) {
	if os.Getenv("AGENTMUX_FAKE_TMUX_HELPER") != "1" {
		return
	}

	if invFile := os.Getenv("AGENTMUX_FAKE_TMUX_INVOCATIONS_FILE"); invFile != "" {
		f, err := os.OpenFile(invFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err == nil {
			_, _ = f.WriteString("1\n")
			_ = f.Close()
		}
	}

	var forwarded []string
	for i, arg := range os.Args {
		if arg == "--" {
			forwarded = os.Args[i+1:]
			break
		}
	}

	if os.Getenv("AGENTMUX_FAKE_TMUX_MODE") == "ignore_signals" {
		signal.Ignore(syscall.SIGHUP, syscall.SIGTERM)
		_, _ = fmt.Fprintln(os.Stdout, "FAKE_IGNORING")
		time.Sleep(10 * time.Second)
		os.Exit(0)
	}

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGHUP, syscall.SIGTERM)
	go func() {
		<-sigCh
		os.Exit(0)
	}()

	ws, err := creackpty.GetsizeFull(os.Stdin)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "GetsizeFull error: %v\n", err)
		os.Exit(2)
	}

	payload, err := json.Marshal(fakeReadyInfo{
		Args: forwarded,
		Term: os.Getenv("TERM"),
		Cols: ws.Cols,
		Rows: ws.Rows,
	})
	if err != nil {
		os.Exit(2)
	}
	_, _ = fmt.Fprintf(os.Stdout, "FAKE_READY %s\n", payload)

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		switch strings.TrimSpace(scanner.Text()) {
		case "PING_REQ":
			_, _ = fmt.Fprintln(os.Stdout, "PONG_RESP")
		case "SIZE_REQ":
			cur, err := creackpty.GetsizeFull(os.Stdin)
			if err != nil {
				os.Exit(3)
			}
			_, _ = fmt.Fprintf(os.Stdout, "SIZE_RESP %dx%d\n", cur.Cols, cur.Rows)
		case "EXIT_REQ":
			os.Exit(0)
		}
	}
	os.Exit(0)
}

func newFakeTmuxExecutable(t *testing.T) (string, string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	dir := t.TempDir()
	invFile := filepath.Join(dir, "invocations.log")
	scriptPath := filepath.Join(dir, "fake-tmux.sh")
	script := fmt.Sprintf(
		"#!/bin/sh\nexport AGENTMUX_FAKE_TMUX_HELPER=1\nexport AGENTMUX_FAKE_TMUX_INVOCATIONS_FILE=%q\nexec %q -test.run=^TestFakeTmuxHelperProcess$ -- \"$@\"\n",
		invFile,
		exe,
	)
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake tmux script: %v", err)
	}
	return scriptPath, invFile
}

type ptyCollector struct {
	mu   sync.Mutex
	buf  bytes.Buffer
	ch   chan struct{}
	done chan struct{}
}

func newPTYCollector(r io.Reader) *ptyCollector {
	c := &ptyCollector{
		ch:   make(chan struct{}, 1),
		done: make(chan struct{}),
	}
	go func() {
		defer close(c.done)
		tmp := make([]byte, 4096)
		for {
			n, err := r.Read(tmp)
			if n > 0 {
				c.mu.Lock()
				_, _ = c.buf.Write(tmp[:n])
				c.mu.Unlock()
				select {
				case c.ch <- struct{}{}:
				default:
				}
			}
			if err != nil {
				return
			}
		}
	}()
	return c
}

func (c *ptyCollector) snapshot() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.String()
}

func (c *ptyCollector) waitFor(t *testing.T, substr string, timeout time.Duration) string {
	t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		snap := c.snapshot()
		if strings.Contains(snap, substr) {
			return snap
		}
		select {
		case <-c.ch:
		case <-c.done:
			snap = c.snapshot()
			if strings.Contains(snap, substr) {
				return snap
			}
			t.Fatalf("pty stream closed before %q appeared; output=%q", substr, snap)
		case <-timer.C:
			t.Fatalf("timed out waiting for %q; output=%q", substr, c.snapshot())
		}
	}
}

func (c *ptyCollector) waitClosed(t *testing.T, timeout time.Duration) {
	t.Helper()
	select {
	case <-c.done:
	case <-time.After(timeout):
		t.Fatalf("timed out waiting for pty reader to close")
	}
}

func parseFakeReady(t *testing.T, raw string) fakeReadyInfo {
	t.Helper()
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if after, ok := strings.CutPrefix(line, "FAKE_READY "); ok {
			var info fakeReadyInfo
			if err := json.Unmarshal([]byte(after), &info); err != nil {
				t.Fatalf("unmarshal FAKE_READY %q: %v", after, err)
			}
			return info
		}
	}
	t.Fatalf("FAKE_READY line not found in %q", raw)
	return fakeReadyInfo{}
}

type stubSession struct{}

func (stubSession) Read([]byte) (int, error)   { return 0, io.EOF }
func (stubSession) Write(p []byte) (int, error) { return len(p), nil }
func (stubSession) Resize(uint16, uint16) error { return nil }
func (stubSession) Close() error                { return nil }
func (stubSession) Wait() error                 { return nil }
func (stubSession) Terminate() error            { return nil }

func TestNewManagerWithStarter_And_StartGuards(t *testing.T) {
	var nilMgr *Manager
	if _, err := nilMgr.Start(context.Background(), "$1", 80, 24); err == nil {
		t.Fatal("expected error when calling Start on nil *Manager")
	}

	emptyMgr := NewManagerWithStarter(nil)
	if _, err := emptyMgr.Start(context.Background(), "$1", 80, 24); err == nil {
		t.Fatal("expected error when calling Start with nil Starter")
	}

	type ctxKey struct{}
	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")
	wantSess := stubSession{}
	var gotID string
	var gotCols, gotRows uint16
	var gotMarker any

	mgr := NewManagerWithStarter(func(c context.Context, tmuxID string, cols, rows uint16) (Session, error) {
		gotMarker = c.Value(ctxKey{})
		gotID = tmuxID
		gotCols = cols
		gotRows = rows
		return wantSess, nil
	})

	sess, err := mgr.Start(ctx, "$55", 132, 43)
	if err != nil {
		t.Fatalf("Start unexpected error: %v", err)
	}
	if sess != wantSess || gotMarker != "marker" || gotID != "$55" || gotCols != 132 || gotRows != 43 {
		t.Fatalf("unexpected starter capture: sess=%T marker=%v id=%q size=%dx%d", sess, gotMarker, gotID, gotCols, gotRows)
	}

	wantErr := errors.New("boom")
	errMgr := NewManagerWithStarter(func(context.Context, string, uint16, uint16) (Session, error) {
		return nil, wantErr
	})
	if _, err := errMgr.Start(context.Background(), "$55", 80, 24); !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
}

func TestNewManager_DefaultBinaryResolutionAndStartErrors(t *testing.T) {
	mgr := NewManager("", "sock-alpha")
	if mgr.tmuxBin == "" {
		t.Fatal("expected non-empty resolved tmux binary when tmuxBin is empty")
	}
	if mgr.tmuxSocket != "sock-alpha" {
		t.Fatalf("tmuxSocket = %q, want sock-alpha", mgr.tmuxSocket)
	}

	missingBin := filepath.Join(t.TempDir(), "missing-tmux-binary")
	badMgr := NewManager(missingBin, "")
	if _, err := badMgr.Start(context.Background(), "$1", 80, 24); err == nil {
		t.Fatal("expected error starting missing tmux binary")
	}
}

func TestDefaultStarter_ValidationArgsTermAndOSPTYSessionLifecycle(t *testing.T) {
	fakeBin, invFile := newFakeTmuxExecutable(t)
	ctx := context.Background()

	mgr := NewManager(fakeBin, "")
	for _, invalidID := range []string{"", "42", "$abc", "%9", "$1;uname"} {
		if _, err := mgr.Start(ctx, invalidID, 80, 24); err == nil {
			t.Fatalf("expected validation error for tmuxID %q", invalidID)
		}
	}
	if data, err := os.ReadFile(invFile); err == nil && len(data) > 0 {
		t.Fatalf("fake tmux binary should not have been invoked on invalid IDs, got %q", string(data))
	}

	origTerm, hadTerm := os.LookupEnv("TERM")
	if err := os.Unsetenv("TERM"); err != nil {
		t.Fatalf("unset TERM: %v", err)
	}
	t.Cleanup(func() {
		if hadTerm {
			_ = os.Setenv("TERM", origTerm)
		} else {
			_ = os.Unsetenv("TERM")
		}
	})

	sess, err := mgr.Start(ctx, "$42", 100, 30)
	if err != nil {
		t.Fatalf("Start($42): %v", err)
	}
	defer func() { _ = sess.Terminate() }()

	collector := newPTYCollector(sess)
	rawReady := collector.waitFor(t, "}\r\n", 5*time.Second)
	info := parseFakeReady(t, rawReady)
	wantArgs := []string{"attach-session", "-d", "-t", "=$42"}
	if !reflect.DeepEqual(info.Args, wantArgs) {
		t.Fatalf("args = %v, want %v", info.Args, wantArgs)
	}
	if info.Term != "xterm-256color" {
		t.Fatalf("TERM fallback = %q, want xterm-256color", info.Term)
	}
	if info.Cols != 100 || info.Rows != 30 {
		t.Fatalf("initial PTY size = %dx%d, want 100x30", info.Cols, info.Rows)
	}

	if _, err := sess.Write([]byte("PING_REQ\n")); err != nil {
		t.Fatalf("sess.Write(PING_REQ): %v", err)
	}
	collector.waitFor(t, "PONG_RESP", 5*time.Second)

	if err := sess.Resize(132, 45); err != nil {
		t.Fatalf("sess.Resize: %v", err)
	}
	if _, err := sess.Write([]byte("SIZE_REQ\n")); err != nil {
		t.Fatalf("sess.Write(SIZE_REQ): %v", err)
	}
	collector.waitFor(t, "SIZE_RESP 132x45", 5*time.Second)

	if err := sess.Terminate(); err != nil {
		t.Fatalf("first Terminate: %v", err)
	}
	if err := sess.Terminate(); err != nil {
		t.Fatalf("second Terminate: %v", err)
	}
	collector.waitClosed(t, 3*time.Second)
	_ = sess.Wait()
	_ = sess.Wait()
	if err := sess.Close(); err != nil {
		t.Fatalf("idempotent Close after Terminate: %v", err)
	}

	t.Setenv("TERM", "screen-256color")
	sockMgr := NewManager(fakeBin, "custom-sock")
	sess2, err := sockMgr.Start(ctx, "$7", 90, 25)
	if err != nil {
		t.Fatalf("Start($7): %v", err)
	}
	defer func() { _ = sess2.Terminate() }()

	collector2 := newPTYCollector(sess2)
	ready2 := collector2.waitFor(t, "}\r\n", 5*time.Second)
	info2 := parseFakeReady(t, ready2)
	wantSockArgs := []string{"-L", "custom-sock", "attach-session", "-d", "-t", "=$7"}
	if !reflect.DeepEqual(info2.Args, wantSockArgs) {
		t.Fatalf("socket args = %v, want %v", info2.Args, wantSockArgs)
	}
	if info2.Term != "screen-256color" {
		t.Fatalf("preserved TERM = %q, want screen-256color", info2.Term)
	}
	if info2.Cols != 90 || info2.Rows != 25 {
		t.Fatalf("initial PTY size = %dx%d, want 90x25", info2.Cols, info2.Rows)
	}

	if _, err := sess2.Write([]byte("EXIT_REQ\n")); err != nil {
		t.Fatalf("sess2.Write(EXIT_REQ): %v", err)
	}
	if err := sess2.Wait(); err != nil {
		t.Fatalf("sess2.Wait on clean exit: %v", err)
	}
	if err := sess2.Close(); err != nil {
		t.Fatalf("sess2.Close: %v", err)
	}
	collector2.waitClosed(t, 3*time.Second)
}

func TestOSPTYSession_TerminateKillFallback(t *testing.T) {
	fakeBin, _ := newFakeTmuxExecutable(t)
	t.Setenv("AGENTMUX_FAKE_TMUX_MODE", "ignore_signals")

	mgr := NewManager(fakeBin, "")
	sess, err := mgr.Start(context.Background(), "$9", 80, 24)
	if err != nil {
		t.Fatalf("Start($9): %v", err)
	}

	collector := newPTYCollector(sess)
	collector.waitFor(t, "FAKE_IGNORING", 5*time.Second)

	done := make(chan error, 1)
	go func() {
		done <- sess.Terminate()
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Terminate error: %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("Terminate hung instead of killing unresponsive attach process")
	}
	collector.waitClosed(t, 3*time.Second)
}

func TestManager_RealTmuxNonDestructiveTerminate(t *testing.T) {
	bin := tmux.ResolveTmuxBinary()
	if _, err := exec.LookPath(bin); err != nil {
		t.Skipf("tmux binary %q unavailable: %v", bin, err)
	}

	t.Setenv("TMUX", "")
	t.Setenv("TERM", "xterm-256color")
	sock := fmt.Sprintf("amux-pty-%d-%d", os.Getpid(), time.Now().UnixNano())
	t.Cleanup(func() {
		_ = exec.Command(bin, "-L", sock, "kill-server").Run()
	})

	runTmux := func(args ...string) string {
		t.Helper()
		full := append([]string{"-L", sock}, args...)
		out, err := exec.Command(bin, full...).CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %s: %v (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
		return strings.TrimSpace(string(out))
	}

	sessionID := runTmux("-f", "/dev/null", "new-session", "-d", "-s", "work", "-P", "-F", "#{session_id}", "/bin/sh")
	if err := tmux.ValidateTmuxID(sessionID); err != nil {
		t.Fatalf("unexpected session_id %q: %v", sessionID, err)
	}

	mgr := NewManager(bin, sock)
	sess, err := mgr.Start(context.Background(), sessionID, 92, 28)
	if err != nil {
		t.Fatalf("mgr.Start(%s): %v", sessionID, err)
	}
	defer func() { _ = sess.Terminate() }()

	collector := newPTYCollector(sess)

	waitClientSize := func(want string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			got := runTmux("list-clients", "-t", "="+sessionID, "-F", "#{client_width}x#{client_height}")
			if got == want {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("client size = %q, want %q", got, want)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}

	waitClientSize("92x28")

	if _, err := sess.Write([]byte("printf 'ATTACH_ECHO_%d\\n' $((19+23))\n")); err != nil {
		t.Fatalf("sess.Write: %v", err)
	}
	collector.waitFor(t, "ATTACH_ECHO_42", 5*time.Second)

	if err := sess.Resize(114, 34); err != nil {
		t.Fatalf("sess.Resize: %v", err)
	}
	waitClientSize("114x34")

	if err := sess.Terminate(); err != nil {
		t.Fatalf("sess.Terminate: %v", err)
	}
	collector.waitClosed(t, 3*time.Second)

	if err := exec.Command(bin, "-L", sock, "has-session", "-t", "="+sessionID).Run(); err != nil {
		t.Fatalf("detached tmux session %s was killed when PTY attach client terminated: %v", sessionID, err)
	}
	if clients := runTmux("list-clients", "-t", "="+sessionID); clients != "" {
		t.Fatalf("expected zero attached clients after Terminate, got %q", clients)
	}
}

func TestClampTerminalSize(t *testing.T) {
	cases := []struct {
		name     string
		inCols   int
		inRows   int
		wantCols uint16
		wantRows uint16
	}{
		{name: "zero defaults", inCols: 0, inRows: 0, wantCols: 120, wantRows: 40},
		{name: "negative defaults", inCols: -10, inRows: -3, wantCols: 120, wantRows: 40},
		{name: "below minimum clamps up", inCols: 4, inRows: 2, wantCols: 10, wantRows: 5},
		{name: "exact minimum boundary", inCols: 10, inRows: 5, wantCols: 10, wantRows: 5},
		{name: "in-bounds unchanged", inCols: 132, inRows: 43, wantCols: 132, wantRows: 43},
		{name: "exact maximum boundary", inCols: 500, inRows: 200, wantCols: 500, wantRows: 200},
		{name: "above maximum clamps down", inCols: 999, inRows: 450, wantCols: 500, wantRows: 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotCols, gotRows := ClampTerminalSize(tc.inCols, tc.inRows)
			if gotCols != tc.wantCols || gotRows != tc.wantRows {
				t.Fatalf("ClampTerminalSize(%d, %d) = (%d, %d), want (%d, %d)",
					tc.inCols, tc.inRows, gotCols, gotRows, tc.wantCols, tc.wantRows)
			}
		})
	}
}

package pty

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	creackpty "github.com/creack/pty"
	"github.com/steeliron550-ui/agentmux/internal/tmux"
)

// Session represents an attached PTY process handle (e.g. `tmux attach-session`).
type Session interface {
	io.ReadWriteCloser
	Resize(cols, rows uint16) error
	Wait() error
	Terminate() error
}

// Starter starts a PTY attach session for a given tmux session ID.
type Starter func(ctx context.Context, tmuxID string, cols, rows uint16) (Session, error)

// Manager attaches PTY client handles to `tmux attach-session` processes.
type Manager struct {
	tmuxBin    string
	tmuxSocket string
	starter    Starter
}

// NewManager creates a Manager backed by `creack/pty` running `<tmuxBin> [-L <socket>] attach-session -d -t =<tmuxID>`.
func NewManager(tmuxBin, tmuxSocket string) *Manager {
	if tmuxBin == "" {
		tmuxBin = tmux.ResolveTmuxBinary()
	}
	m := &Manager{
		tmuxBin:    tmuxBin,
		tmuxSocket: tmuxSocket,
	}
	m.starter = m.defaultStarter
	return m
}

// NewManagerWithStarter creates a Manager with a custom Starter (for unit testing).
func NewManagerWithStarter(starter Starter) *Manager {
	return &Manager{
		starter: starter,
	}
}

// Start opens an attached PTY session for tmuxID at the given initial dimensions.
func (m *Manager) Start(ctx context.Context, tmuxID string, cols, rows uint16) (Session, error) {
	if m == nil || m.starter == nil {
		return nil, fmt.Errorf("pty manager starter is not configured")
	}
	return m.starter(ctx, tmuxID, cols, rows)
}

type osPTYSession struct {
	ptmx     *os.File
	cmd      *exec.Cmd
	once     sync.Once
	termOnce sync.Once
	waitOnce sync.Once
	waitErr  error
}

func (s *osPTYSession) Read(p []byte) (int, error)  { return s.ptmx.Read(p) }
func (s *osPTYSession) Write(p []byte) (int, error) { return s.ptmx.Write(p) }

func (s *osPTYSession) Resize(cols, rows uint16) error {
	return creackpty.Setsize(s.ptmx, &creackpty.Winsize{
		Cols: cols,
		Rows: rows,
	})
}

func (s *osPTYSession) Close() error {
	var err error
	s.once.Do(func() {
		err = s.ptmx.Close()
	})
	return err
}

func (s *osPTYSession) Wait() error {
	s.waitOnce.Do(func() {
		if s.cmd != nil {
			s.waitErr = s.cmd.Wait()
		}
	})
	return s.waitErr
}

// Terminate stops ONLY the `tmux attach-session` client process and closes its PTY fd.
// It NEVER kills the underlying tmux session.
func (s *osPTYSession) Terminate() error {
	s.termOnce.Do(func() {
		_ = s.Close()
		if s.cmd != nil && s.cmd.Process != nil {
			_ = s.cmd.Process.Signal(syscall.SIGHUP)
			_ = s.cmd.Process.Signal(syscall.SIGTERM)
			done := make(chan struct{})
			go func() {
				_ = s.Wait()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(500 * time.Millisecond):
				_ = s.cmd.Process.Kill()
				<-done
			}
		}
	})
	return nil
}

func (m *Manager) defaultStarter(_ context.Context, tmuxID string, cols, rows uint16) (Session, error) {
	if err := tmux.ValidateTmuxID(tmuxID); err != nil {
		return nil, err
	}

	args := make([]string, 0, 7)
	if m.tmuxSocket != "" {
		args = append(args, "-L", m.tmuxSocket)
	}
	args = append(args, "attach-session", "-d", "-t", "="+tmuxID)

	// Intentionally NOT exec.CommandContext on the attach process lifetime unless Terminate() is called explicitly,
	// and Terminate() only signals the attach client process, leaving the detached tmux session alive.
	cmd := exec.Command(m.tmuxBin, args...)
	env := os.Environ()
	hasTerm := false
	for _, e := range env {
		if len(e) >= 5 && e[:5] == "TERM=" {
			hasTerm = true
			break
		}
	}
	if !hasTerm {
		env = append(env, "TERM=xterm-256color")
	}
	cmd.Env = env

	ptmx, err := creackpty.StartWithSize(cmd, &creackpty.Winsize{
		Cols: cols,
		Rows: rows,
	})
	if err != nil {
		return nil, fmt.Errorf("start pty for tmux attach %s: %w", tmuxID, err)
	}

	return &osPTYSession{
		ptmx: ptmx,
		cmd:  cmd,
	}, nil
}

func ClampTerminalSize(cols, rows int) (uint16, uint16) {
	if cols <= 0 {
		cols = 120
	} else if cols < 10 {
		cols = 10
	} else if cols > 500 {
		cols = 500
	}
	if rows <= 0 {
		rows = 40
	} else if rows < 5 {
		rows = 5
	} else if rows > 200 {
		rows = 200
	}
	return uint16(cols), uint16(rows)
}

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db   *sql.DB
	path string
}

type PendingContinuation struct {
	ID                int64  `json:"id"`
	TmuxSessionID     string `json:"tmux_session_id"`
	TmuxSessionName   string `json:"tmux_session_name"`
	TmuxCreatedAt     int64  `json:"tmux_created_at"`
	AgentType         string `json:"agent_type"`
	ProfileID         string `json:"profile_id"`
	ChildCID          string `json:"child_cid"`
	ChildAVSessionID  string `json:"child_av_session_id"`
	ParentAVSessionID string `json:"parent_av_session_id"`
	Status            string `json:"status"` // "pending" | "synced" | "failed"
	ErrorMessage      string `json:"error_message"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
	SyncedAt          string `json:"synced_at,omitempty"`
}

type HiddenSession struct {
	TmuxSessionID   string `json:"tmux_session_id"`
	TmuxCreatedAt   int64  `json:"tmux_created_at"`
	TmuxSessionName string `json:"tmux_session_name"`
	HiddenAt        string `json:"hidden_at"`
}

type TmuxIdentity struct {
	TmuxSessionID string
	TmuxCreatedAt int64
}

type RuntimeState struct {
	SessionKey    string `json:"session_key"`
	AVSessionID   string `json:"av_session_id"`
	TmuxSessionID string `json:"tmux_session_id"`
	AgentType     string `json:"agent_type"`
	ProfileID     string `json:"profile_id"`
	State         string `json:"state"`
	Detail        string `json:"detail"`
	UnreadDone    bool   `json:"unread_done"`
	UpdatedAt     string `json:"updated_at"`
}

type Preferences struct {
	LaunchMode            string `json:"launch_mode"`
	ProfileStrategy       string `json:"profile_strategy"`
	DefaultProfile        string `json:"default_profile"`
	InjectParentContext   bool   `json:"inject_parent_context"`
	ContextPromptTemplate string `json:"context_prompt_template"`
	Theme                 string `json:"theme"`
	FontSize              int    `json:"font_size"`
	NotifyOnWaiting       bool   `json:"notify_on_waiting"`
	NotifyOnDone          bool   `json:"notify_on_done"`
}

func DefaultPreferences() Preferences {
	return Preferences{
		LaunchMode:            "direct",
		ProfileStrategy:       "inherit",
		DefaultProfile:        "agy",
		InjectParentContext:   true,
		ContextPromptTemplate: "前序会话 ID: {{parent_cid}}，请结合该会话上下文继续后续任务：",
		Theme:                 "dark",
		FontSize:              14,
		NotifyOnWaiting:       true,
		NotifyOnDone:          true,
	}
}

func Open(dbPath string) (*Store, error) {
	if dbPath == "" {
		return nil, errors.New("empty db path")
	}
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create db dir %s: %w", dir, err)
	}

	absPath, err := filepath.Abs(dbPath)
	if err != nil {
		absPath = dbPath
	}

	u := url.URL{
		Scheme: "file",
		Path:   absPath,
	}
	dsn := u.String() + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", dbPath, err)
	}
	db.SetMaxOpenConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite %s: %w", dbPath, err)
	}

	s := &Store{db: db, path: absPath}
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) migrate(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS pending_continuations (
    id                    INTEGER PRIMARY KEY AUTOINCREMENT,
    tmux_session_id       TEXT NOT NULL UNIQUE,
    tmux_session_name     TEXT NOT NULL,
    tmux_created_at       INTEGER NOT NULL,
    agent_type            TEXT NOT NULL,
    profile_id            TEXT NOT NULL DEFAULT '',
    child_cid             TEXT NOT NULL DEFAULT '',
    child_av_session_id   TEXT NOT NULL DEFAULT '',
    parent_av_session_id  TEXT NOT NULL,
    status                TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','synced','failed')),
    error_message         TEXT NOT NULL DEFAULT '',
    created_at            TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
    updated_at            TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
    synced_at             TEXT
);
CREATE INDEX IF NOT EXISTS idx_pending_status ON pending_continuations(status);

CREATE TABLE IF NOT EXISTS hidden_sessions (
    tmux_session_id   TEXT NOT NULL,
    tmux_created_at   INTEGER NOT NULL,
    tmux_session_name TEXT NOT NULL DEFAULT '',
    hidden_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
    PRIMARY KEY (tmux_session_id, tmux_created_at)
);

CREATE TABLE IF NOT EXISTS runtime_states (
    session_key     TEXT PRIMARY KEY,
    av_session_id   TEXT NOT NULL DEFAULT '',
    tmux_session_id TEXT NOT NULL DEFAULT '',
    agent_type      TEXT NOT NULL,
    profile_id      TEXT NOT NULL DEFAULT '',
    state           TEXT NOT NULL CHECK (state IN ('working','waiting_input','done','idle','shell','other')),
    detail          TEXT NOT NULL DEFAULT '',
    unread_done     INTEGER NOT NULL DEFAULT 0,
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);

CREATE TABLE IF NOT EXISTS preferences (
    key        TEXT PRIMARY KEY,
    value_json TEXT NOT NULL,
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
`
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("migrate sqlite schema: %w", err)
	}
	return nil
}

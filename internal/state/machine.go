package state

import (
	"sync"
	"time"

	"github.com/steeliron550-ui/agentmux/internal/store"
)

const (
	StateWorking      = "working"
	StateWaitingInput = "waiting_input"
	StateDone         = "done"
	StateIdle         = "idle"
	StateShell        = "shell"
	StateOther        = "other"
	StateGhost        = "ghost"
)

func StatePriority(st string) int {
	switch st {
	case StateWaitingInput:
		return 3
	case StateDone:
		return 2
	case StateWorking:
		return 1
	default:
		return 0
	}
}

type LiveSessionInfo struct {
	NodeKey         string
	TmuxSessionID   string
	TmuxCreatedAt   int64
	TmuxSessionName string
	AgentPaneID     string
	BellFlag        bool
	ActivityAt      int64
	AgentType       string
	ProfileID       string
	AVSessionID     string
	RawCID          string
	Title           string
	Project         string
	Hidden          bool
}

type SessionState struct {
	NodeKey       string `json:"node_key"`
	TmuxSessionID string `json:"tmux_session_id,omitempty"`
	AVSessionID   string `json:"av_session_id,omitempty"`
	AgentType     string `json:"agent_type"`
	ProfileID     string `json:"profile_id,omitempty"`
	State         string `json:"state"`
	Detail        string `json:"detail,omitempty"`
	UnreadDone    bool   `json:"unread_done"`
	UpdatedAt     string `json:"updated_at"`
}

type JumpTarget struct {
	NodeKey       string `json:"node_key,omitempty"`
	TmuxSessionID string `json:"tmux_session_id,omitempty"`
	State         string `json:"state,omitempty"`
}

type SSEEvent struct {
	Event string `json:"-"`
	Data  any    `json:"data"`
}

type StateChangedPayload struct {
	NodeKey       string `json:"node_key"`
	TmuxSessionID string `json:"tmux_session_id,omitempty"`
	AVSessionID   string `json:"av_session_id,omitempty"`
	Title         string `json:"title"`
	Project       string `json:"project"`
	ProfileID     string `json:"profile_id"`
	State         string `json:"state"`
	Detail        string `json:"detail"`
	UnreadDone    bool   `json:"unread_done"`
	UnreadCount   int    `json:"unread_count"`
	ShouldNotify  bool   `json:"should_notify"`
	Timestamp     string `json:"timestamp"`
}

type TreeUpdatedPayload struct {
	Reason    string `json:"reason"`
	Timestamp string `json:"timestamp"`
}

type HeartbeatPayload struct {
	TS string `json:"ts"`
}

type focusTarget struct {
	nodeKey       string
	tmuxSessionID string
	avSessionID   string
}

type sessionRecord struct {
	nodeKey        string
	tmuxSessionID  string
	tmuxCreatedAt  int64
	avSessionID    string
	agentType      string
	profileID      string
	title          string
	project        string
	agentPaneID    string
	hidden         bool
	state          string
	detail         string
	unreadDone     bool
	hasHooks       bool
	updatedAt      time.Time
	lastOutputAt   time.Time
	lastBellAt     time.Time
	burstStart     time.Time
	burstBytes     int
	tmuxActivityAt int64
	lastCaptureSum string
}

type Machine struct {
	store *store.Store
	nowFn func() time.Time

	mu      sync.RWMutex
	records []*sessionRecord
	byTmux  map[string]*sessionRecord
	byAV    map[string]*sessionRecord

	avToTmux map[string]string
	tmuxToAV map[string]string

	focusClients map[string]focusTarget

	persistCh chan store.RuntimeState

	subMu       sync.RWMutex
	nextSubID   uint64
	subscribers map[uint64]chan SSEEvent
}

func NewMachine(st *store.Store) *Machine {
	m := &Machine{
		store:        st,
		nowFn:        time.Now,
		byTmux:       make(map[string]*sessionRecord),
		byAV:         make(map[string]*sessionRecord),
		avToTmux:     make(map[string]string),
		tmuxToAV:     make(map[string]string),
		focusClients: make(map[string]focusTarget),
		persistCh:    make(chan store.RuntimeState, 512),
		subscribers:  make(map[uint64]chan SSEEvent),
	}
	return m
}

func (m *Machine) SetNowFunc(fn func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if fn != nil {
		m.nowFn = fn
	}
}

func (m *Machine) now() time.Time {
	if m.nowFn != nil {
		return m.nowFn().UTC()
	}
	return time.Now().UTC()
}

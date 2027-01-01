package tree

import (
	"github.com/steeliron550-ui/agentmux/internal/agentsview"
	"github.com/steeliron550-ui/agentmux/internal/config"
	"github.com/steeliron550-ui/agentmux/internal/provider"
	"github.com/steeliron550-ui/agentmux/internal/state"
	"github.com/steeliron550-ui/agentmux/internal/store"
	"github.com/steeliron550-ui/agentmux/internal/tmux"
)

type TreeNode struct {
	NodeKey         string      `json:"node_key"`                    // "av:<av_id>" if av_id known, else "tmux:<sid>:<created>"
	Kind            string      `json:"kind"`                        // "live" | "ghost"
	AgentType       string      `json:"agent_type"`                  // "agy" | "claude" | "shell" | "other"
	ProfileID       string      `json:"profile_id"`                  // "agy" | "agy2" | ...
	ProfileColor    string      `json:"profile_color"`               // hex color
	Title           string      `json:"title"`
	Project         string      `json:"project"`
	ProjectColor    string      `json:"project_color"`
	CWD             string      `json:"cwd"`
	AVSessionID     string      `json:"av_session_id,omitempty"`
	RawCID          string      `json:"raw_cid,omitempty"`
	TmuxSessionID   string      `json:"tmux_session_id,omitempty"`   // "$117"
	TmuxSessionName string      `json:"tmux_session_name,omitempty"` // "autodl-tmp-10"
	AgentPaneID     string      `json:"agent_pane_id,omitempty"`     // "%175"
	TmuxCreatedAt   int64       `json:"tmux_created_at,omitempty"`
	TmuxAttached    bool        `json:"tmux_attached,omitempty"`
	Collapsed       bool        `json:"collapsed,omitempty"`
	ParentNodeKey   string      `json:"parent_node_key,omitempty"`
	PendingSync     bool        `json:"pending_sync,omitempty"`
	PendingStatus   string      `json:"pending_status,omitempty"` // "pending" | "failed"
	State           string      `json:"state"`                    // "working"|"waiting_input"|"done"|"idle"|"shell"|"other"|"ghost"
	StateDetail     string      `json:"state_detail,omitempty"`
	UnreadDone      bool        `json:"unread_done"`
	StartedAt       string      `json:"started_at,omitempty"`
	EndedAt         string      `json:"ended_at,omitempty"`
	MessageCount    int         `json:"message_count,omitempty"`
	Children        []*TreeNode `json:"children"`
}

type TreeResponse struct {
	Roots       []*TreeNode `json:"roots"`
	Collapsed   []*TreeNode `json:"collapsed"`
	UnreadCount int         `json:"unread_count"`
	Projects    []string    `json:"projects"`
	SyncedAt    string      `json:"synced_at"`
}

type BuildResult struct {
	Tree         *TreeResponse
	LiveSessions []state.LiveSessionInfo
}

type Builder struct {
	tmux         tmux.Client
	av           agentsview.Client
	store        *store.Store
	registry     *provider.Registry
	projects     *config.ProjectRegistry
	stateMachine *state.Machine
	onPendingCID func()
}

func NewBuilder(
	tmuxClient tmux.Client,
	avClient agentsview.Client,
	st *store.Store,
	reg *provider.Registry,
	proj *config.ProjectRegistry,
	sm *state.Machine,
) *Builder {
	return &Builder{
		tmux:         tmuxClient,
		av:           avClient,
		store:        st,
		registry:     reg,
		projects:     proj,
		stateMachine: sm,
	}
}

func (b *Builder) SetOnPendingCIDCallback(fn func()) {
	b.onPendingCID = fn
}

type inspectedLive struct {
	tmuxSess     tmux.Session
	selectedPane tmux.Pane
	bellFlag     bool
	detected     *provider.DetectedSession
	project      string
	projectColor string
	hidden       bool
	nodeKey      string
}

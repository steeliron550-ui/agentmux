package store

import (
	"database/sql"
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

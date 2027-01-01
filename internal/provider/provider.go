package provider

type Profile struct {
	ID      string `json:"id"`    // "agy", "agy2", "agy3", "agy4"
	Label   string `json:"label"` // "agy", "agy2", ...
	Color   string `json:"color"` // "#1565C0", "#E65100", "#8E24AA", "#00838F"
	DataDir string `json:"-"`
	Binary  string `json:"-"`
}

type DetectedSession struct {
	AgentType   string   // "agy" | "claude" | "shell" | "other"
	Profile     *Profile // nil if N/A
	RawCID      string   // e.g. UUID from presence/<cid>.lock
	AVSessionID string   // e.g. "antigravity-cli:<cid>"
	Title       string   // Agent-derived title (pbtxt / summaries db)
}

type LaunchRequest struct {
	ProfileID     string
	Mode          string // "direct" | "shell"
	ResumeCID     string // non-empty for Revive
	InitialPrompt string // non-empty when -i / --prompt-interactive should be used
	PrefillText   string // non-empty when interactive prompt should be prefilled without Enter
}

type LaunchPlan struct {
	ShellCommand string // command passed to tmux new-session; "" for plain shell
	PrefillText  string // text to type via tmux send-keys -l after startup delay (when not using -i)
}

type HookSignal struct {
	AgentType   string
	RawCID      string
	AVSessionID string
	ProfileID   string
	EventName   string // normalized: "session_start"|"pre_invocation"|"pre_tool"|"post_tool"|"post_invocation"|"stop"
	ToolName    string
	WaitingHint bool // true for ask_question / AskUserQuestion / ExitPlanMode / Stop error
	Detail      string
	CWD         string
	ErrorText   string
	Canceled    bool
}

type AgentProvider interface {
	Type() string
	MatchCommand(paneCmd string, panePID int) bool
	InspectPane(paneCmd string, panePID int, paneTitle string) (*DetectedSession, error)
	Profiles() []Profile
	BuildLaunchPlan(req LaunchRequest) (LaunchPlan, error)
	ParseHook(payload []byte) (*HookSignal, error)
}

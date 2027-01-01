package state

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/steeliron550-ui/agentmux/internal/provider"
	"github.com/steeliron550-ui/agentmux/internal/store"
)

func TestAliasUpgradePreservesStateAndFocus(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	m := NewMachine(st)
	ctx := context.Background()

	// 1. Live session starts with only tmux ID
	m.SyncLiveSessions([]LiveSessionInfo{{
		NodeKey:       "tmux:$117:1000",
		TmuxSessionID: "$117",
		TmuxCreatedAt: 1000,
		AgentType:     "agy",
		ProfileID:     "agy",
		Title:         "session-1",
	}})

	// User focuses via tmux key before cid is known
	m.SetFocus(ctx, "client-1", "tmux:$117:1000", "$117")

	// 2. Hook arrives with av_session_id (before tree refresh attaches avID to tmux)
	if err := m.HandleHook(ctx, &provider.HookSignal{
		AgentType:   "agy",
		RawCID:      "cid-1",
		AVSessionID: "antigravity-cli:cid-1",
		ProfileID:   "agy",
		EventName:   "pre_invocation",
	}); err != nil {
		t.Fatal(err)
	}

	// 3. Tree refresh discovers av_session_id on $117 -> node_key upgrades to av:...
	m.SyncLiveSessions([]LiveSessionInfo{{
		NodeKey:       "av:antigravity-cli:cid-1",
		TmuxSessionID: "$117",
		TmuxCreatedAt: 1000,
		AVSessionID:   "antigravity-cli:cid-1",
		AgentType:     "agy",
		ProfileID:     "agy",
		Title:         "session-1",
	}})

	got := m.GetNodeState("av:antigravity-cli:cid-1", "$117", "antigravity-cli:cid-1", "agy")
	if got.State != StateWorking {
		t.Fatalf("expected StateWorking after alias merge, got %+v", got)
	}

	// 4. Stop hook arrives while client-1 is focused -> should go directly to idle (not done)
	if err := m.HandleHook(ctx, &provider.HookSignal{
		AgentType:   "agy",
		AVSessionID: "antigravity-cli:cid-1",
		EventName:   "stop",
	}); err != nil {
		t.Fatal(err)
	}
	gotAfterStop := m.GetNodeState("av:antigravity-cli:cid-1", "$117", "antigravity-cli:cid-1", "agy")
	if gotAfterStop.State != StateIdle || gotAfterStop.UnreadDone {
		t.Fatalf("expected focused stop -> idle (unread_done=false), got %+v", gotAfterStop)
	}
}

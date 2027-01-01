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

func TestHookFlowFocusClearsDoneNotWaitingAndJumpPriority(t *testing.T) {
	m := NewMachine(nil)
	ctx := context.Background()

	_, subCh, cancel := m.Subscribe()
	defer cancel()

	m.SyncLiveSessions([]LiveSessionInfo{
		{
			NodeKey:       "av:antigravity-cli:a",
			TmuxSessionID: "$1",
			TmuxCreatedAt: 100,
			AVSessionID:   "antigravity-cli:a",
			AgentType:     "agy",
		},
		{
			NodeKey:       "av:antigravity-cli:b",
			TmuxSessionID: "$2",
			TmuxCreatedAt: 100,
			AVSessionID:   "antigravity-cli:b",
			AgentType:     "agy",
		},
	})

	// Session A -> waiting_input via PreToolUse ask_question
	_ = m.HandleHook(ctx, &provider.HookSignal{
		AgentType:   "agy",
		AVSessionID: "antigravity-cli:a",
		EventName:   "pre_tool",
		ToolName:    "ask_question",
		WaitingHint: true,
		Detail:      "Confirm migration?",
	})

	// Session B -> done via unfocused Stop
	_ = m.HandleHook(ctx, &provider.HookSignal{
		AgentType:   "agy",
		AVSessionID: "antigravity-cli:b",
		EventName:   "stop",
	})

	if m.UnreadCount() != 2 {
		t.Fatalf("UnreadCount = %d, want 2", m.UnreadCount())
	}

	// JumpNext prioritizes waiting_input over done
	jump := m.JumpNext()
	if jump == nil || jump.NodeKey != "av:antigravity-cli:a" || jump.State != StateWaitingInput {
		t.Fatalf("JumpNext = %+v, want session A (waiting_input)", jump)
	}

	// Focusing A does NOT clear waiting_input!
	unread, st := m.SetFocus(ctx, "web-1", "av:antigravity-cli:a", "$1")
	if st != StateWaitingInput || unread != 2 {
		t.Fatalf("focus on waiting_input got (unread=%d, state=%q), want (2, waiting_input)", unread, st)
	}

	// Focusing B DOES clear done -> idle
	unread, st = m.SetFocus(ctx, "web-1", "av:antigravity-cli:b", "$2")
	if st != StateIdle || unread != 1 {
		t.Fatalf("focus on done got (unread=%d, state=%q), want (1, idle)", unread, st)
	}

	// Sending Enter on A's PTY transitions waiting_input -> working
	m.HandlePTYInput("$1", []byte("y\r"))
	stA := m.GetNodeState("av:antigravity-cli:a", "$1", "antigravity-cli:a", "agy")
	if stA.State != StateWorking {
		t.Fatalf("expected waiting_input -> working after Enter, got %+v", stA)
	}

	// Verify SSE events emitted
	var sawWaiting, sawDone bool
	for i := 0; i < 6; i++ {
		select {
		case evt := <-subCh:
			if p, ok := evt.Data.(StateChangedPayload); ok {
				if p.State == StateWaitingInput && p.ShouldNotify {
					sawWaiting = true
				}
				if p.State == StateDone && p.ShouldNotify {
					sawDone = true
				}
			}
		default:
		}
	}
	if !sawWaiting || !sawDone {
		t.Errorf("missing SSE events: sawWaiting=%v sawDone=%v", sawWaiting, sawDone)
	}
}

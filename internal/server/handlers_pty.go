package server

import (
	"net/http"
	"strconv"

	"github.com/coder/websocket"
	"github.com/steeliron550-ui/agentmux/internal/pty"
	"github.com/steeliron550-ui/agentmux/internal/tmux"
)

func (s *Server) handlePTYWebSocket(w http.ResponseWriter, r *http.Request) {
	tmuxID := r.PathValue("tmuxID")
	if err := tmux.ValidateTmuxID(tmuxID); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if s.deps.PTYManager == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "pty manager unavailable")
		return
	}

	colsInt, _ := strconv.Atoi(r.URL.Query().Get("cols"))
	rowsInt, _ := strconv.Atoi(r.URL.Query().Get("rows"))
	cols, rows := pty.ClampTerminalSize(colsInt, rowsInt)

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}
	defer conn.CloseNow()

	_ = s.deps.PTYManager.BridgeWebSocket(r.Context(), conn, tmuxID, cols, rows, s.deps.StateMachine)
}

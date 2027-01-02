package server

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func (s *Server) handlePostHook(w http.ResponseWriter, r *http.Request) {
	agent := strings.TrimSpace(r.PathValue("agent"))
	if agent == "" || s.deps.Registry == nil {
		writeJSONError(w, http.StatusNotFound, "unknown agent provider")
		return
	}
	prov, ok := s.deps.Registry.Get(agent)
	if !ok {
		writeJSONError(w, http.StatusNotFound, fmt.Sprintf("unknown agent provider %q", agent))
		return
	}

	payload, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "failed to read hook payload")
		return
	}
	sig, err := prov.ParseHook(payload)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if s.deps.StateMachine != nil {
		if err := s.deps.StateMachine.HandleHook(r.Context(), sig); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

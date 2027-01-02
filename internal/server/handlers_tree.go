package server

import (
	"net/http"
	"strings"
)

func (s *Server) handleGetTree(w http.ResponseWriter, r *http.Request) {
	if s.deps.Builder == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "tree builder unavailable")
		return
	}
	qRefresh := r.URL.Query().Get("refresh")
	refresh := qRefresh == "1" || strings.EqualFold(qRefresh, "true")

	res, err := s.deps.Builder.Build(r.Context(), refresh)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res.Tree)
}

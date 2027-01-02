package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/steeliron550-ui/agentmux/internal/config"
	"github.com/steeliron550-ui/agentmux/internal/tmux"
)

var tmuxInvalidNameCharsRe = regexp.MustCompile(`[.:\s]+`)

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

func (s *Server) resolveCWD(reqCWD, project string) string {
	cwd := strings.TrimSpace(reqCWD)
	if cwd != "" {
		return config.ExpandPath(cwd)
	}
	if project != "" && s.deps.Projects != nil {
		if p, ok := s.deps.Projects.ByName[project]; ok && p.ExpandedPath != "" {
			return p.ExpandedPath
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return home
	}
	return "/"
}

func (s *Server) resolveNewSessionName(ctx context.Context, rawName, project, agentType string) (string, error) {
	if clean := sanitizeTmuxName(rawName); clean != "" {
		return clean, nil
	}

	prefix := project
	if prefix == "" {
		prefix = agentType
	}
	if prefix == "" {
		prefix = "agentmux"
	}
	prefix = sanitizeTmuxName(prefix)

	existing := make(map[string]struct{})
	if sessions, err := s.deps.Tmux.ListSessions(ctx); err == nil {
		for _, ts := range sessions {
			existing[ts.Name] = struct{}{}
		}
	}

	for i := 1; i < 10000; i++ {
		cand := fmt.Sprintf("%s-%d", prefix, i)
		if _, taken := existing[cand]; !taken {
			return cand, nil
		}
	}
	return fmt.Sprintf("%s-%d", prefix, time.Now().Unix()), nil
}

func (s *Server) findSessionPaneID(ctx context.Context, tmuxID string) string {
	panes, err := s.deps.Tmux.ListPanes(ctx)
	if err != nil {
		return ""
	}
	for _, p := range panes {
		if p.SessionID == tmuxID {
			return p.PaneID
		}
	}
	return ""
}

func (s *Server) prefillWhenReady(tmuxID, paneID, agentType, launchMode, prefillText string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	started := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			panes, err := s.deps.Tmux.ListPanes(ctx)
			if err != nil {
				continue
			}
			var targetPane *tmux.Pane
			for i := range panes {
				if panes[i].PaneID == paneID || (paneID == "" && panes[i].SessionID == tmuxID) {
					targetPane = &panes[i]
					break
				}
			}
			if targetPane == nil {
				return
			}

			ready := false
			if launchMode == "direct" && agentType == "agy" && s.deps.Registry != nil {
				if det, err := s.deps.Registry.InspectPane(targetPane.Command, targetPane.PID, targetPane.Title); err == nil && det != nil && det.RawCID != "" {
					ready = true
				}
			}
			if !ready && (launchMode == "shell" || time.Since(started) >= 1500*time.Millisecond) {
				if captured, err := s.deps.Tmux.CapturePane(ctx, targetPane.PaneID, 8); err == nil {
					trimmed := strings.TrimSpace(captured)
					if trimmed != "" && !strings.Contains(trimmed, "[agentmux] exited") {
						ready = true
					}
				}
			}
			if ready {
				_ = s.deps.Tmux.SendKeysLiteral(ctx, targetPane.PaneID, prefillText)
				return
			}
		}
	}
}

func sanitizeTmuxName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	name = tmuxInvalidNameCharsRe.ReplaceAllString(name, "-")
	return strings.Trim(name, "-")
}

func normalizeAVID(id string) string {
	id = strings.TrimSpace(id)
	return strings.TrimPrefix(id, "av:")
}

func extractRawCID(avID string) string {
	avID = normalizeAVID(avID)
	if idx := strings.Index(avID, ":"); idx >= 0 && idx+1 < len(avID) {
		return avID[idx+1:]
	}
	return avID
}

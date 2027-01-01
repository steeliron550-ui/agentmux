package provider

import (
	"path/filepath"
	"regexp"
	"strings"
)

var claudeCmdRe = regexp.MustCompile(`^(re)?claude$`)

type ClaudeProvider struct {
	procRoot string
	binary   string
}

func NewClaudeProvider(procRoot string) *ClaudeProvider {
	if procRoot == "" {
		procRoot = "/proc"
	}
	return &ClaudeProvider{
		procRoot: filepath.Clean(procRoot),
		binary:   "claude",
	}
}

func (p *ClaudeProvider) Type() string { return "claude" }

func (p *ClaudeProvider) Profiles() []Profile {
	return []Profile{
		{
			ID:     "claude",
			Label:  "claude",
			Color:  "#D97706",
			Binary: p.binary,
		},
	}
}

func (p *ClaudeProvider) MatchCommand(paneCmd string, panePID int) bool {
	if claudeCmdRe.MatchString(strings.TrimSpace(paneCmd)) {
		return true
	}
	if panePID <= 0 {
		return false
	}
	pids := collectDescendantPIDs(p.procRoot, panePID, procMaxDepth, procMaxVisitedPIDs)
	for _, pid := range pids {
		comm := readProcComm(p.procRoot, pid)
		if IsShellCommand(comm) {
			continue
		}
		if claudeCmdRe.MatchString(comm) {
			return true
		}
		args := readProcCmdline(p.procRoot, pid)
		if len(args) > 0 {
			base := filepath.Base(args[0])
			if !IsShellCommand(base) && claudeCmdRe.MatchString(base) {
				return true
			}
		}
	}
	return false
}

func (p *ClaudeProvider) InspectPane(paneCmd string, panePID int, paneTitle string) (*DetectedSession, error) {
	prof := p.Profiles()[0]
	det := &DetectedSession{
		AgentType: "claude",
		Profile:   &prof,
	}
	if strings.TrimSpace(paneTitle) != "" && !IsShellCommand(paneTitle) {
		det.Title = strings.TrimSpace(paneTitle)
	}
	return det, nil
}

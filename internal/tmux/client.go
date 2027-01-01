package tmux

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	tmuxSessionIDRe = regexp.MustCompile(`^\$\d+$`)
	tmuxPaneIDRe    = regexp.MustCompile(`^%\d+$`)
)

func ValidateTmuxID(id string) error {
	if !tmuxSessionIDRe.MatchString(id) {
		return fmt.Errorf("invalid tmux session id %q", id)
	}
	return nil
}

func ValidatePaneID(id string) error {
	if !tmuxPaneIDRe.MatchString(id) {
		return fmt.Errorf("invalid tmux pane id %q", id)
	}
	return nil
}

func ValidateTarget(target string) error {
	if tmuxSessionIDRe.MatchString(target) || tmuxPaneIDRe.MatchString(target) {
		return nil
	}
	return fmt.Errorf("invalid tmux target %q", target)
}

func formatTarget(target string) string {
	if strings.HasPrefix(target, "$") {
		return "=" + target
	}
	return target
}

func ShellQuote(s string) string {
	if s == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

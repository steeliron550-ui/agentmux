package tmux

import (
	"context"
	"testing"
)

type recordedCall struct {
	args []string
}

type fakeRunner struct {
	calls []recordedCall
	fn    func(args []string) (string, error)
}

func (f *fakeRunner) Run(_ context.Context, args ...string) (string, error) {
	cp := append([]string(nil), args...)
	f.calls = append(f.calls, recordedCall{args: cp})
	if f.fn != nil {
		return f.fn(cp)
	}
	return "", nil
}

func TestValidateTmuxID(t *testing.T) {
	for _, valid := range []string{"$0", "$117", "$9999"} {
		if err := ValidateTmuxID(valid); err != nil {
			t.Errorf("ValidateTmuxID(%q) unexpected err: %v", valid, err)
		}
	}
	for _, invalid := range []string{"", "117", "$abc", "%10", "$1;rm -rf", "session"} {
		if err := ValidateTmuxID(invalid); err == nil {
			t.Errorf("ValidateTmuxID(%q) expected error", invalid)
		}
	}
}

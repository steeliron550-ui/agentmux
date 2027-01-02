package pty

import (
	"bytes"
	"strconv"
)

const maxOSCBufferBytes = 16 * 1024

// Signal represents a detected BEL or notification OSC sequence in PTY output.
type Signal struct {
	Type string // "bell" | "osc"
	Code int    // 9, 99, 777, 7501 for "osc"
	Body string
}

type scannerState int

const (
	stateNormal scannerState = iota
	stateEsc
	stateInOSC
	stateOSCEsc
)

// OSCScanner incrementally scans terminal output chunks for standalone BEL (\x07)
// and notification OSC sequences (9, 99, 777, 7501) terminated by BEL (\x07) or ST (\x1b\\).
// Sequences may be split arbitrarily across Feed calls.
type OSCScanner struct {
	state scannerState
	buf   bytes.Buffer
}

// NewOSCScanner creates a new streaming OSC/BEL scanner.
func NewOSCScanner() *OSCScanner {
	return &OSCScanner{state: stateNormal}
}

func parseOSCPayload(raw []byte) (Signal, bool) {
	if len(raw) == 0 {
		return Signal{}, false
	}

	codeBytes := raw
	var body string
	if idx := bytes.IndexByte(raw, ';'); idx >= 0 {
		codeBytes = raw[:idx]
		body = string(raw[idx+1:])
	}

	code, err := strconv.Atoi(string(codeBytes))
	if err != nil {
		return Signal{}, false
	}
	switch code {
	case 9, 99, 777, 7501:
		return Signal{
			Type: "osc",
			Code: code,
			Body: body,
		}, true
	default:
		return Signal{}, false
	}
}

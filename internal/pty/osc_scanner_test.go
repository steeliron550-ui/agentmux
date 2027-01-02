package pty

import (
	"reflect"
	"testing"
)

func TestOSCScanner_BELAndOSCVariants(t *testing.T) {
	scanner := NewOSCScanner()

	input := []byte(
		"hello\x07world" +
			"\x1b]9;Approve tool?\x07" +
			"\x1b]99;i=1:d=0;Question\x1b\\" +
			"\x1b]777;notify;AgentMux;Need input\x07" +
			"\x1b]7501;waiting\x1b\\" +
			"\x1b]0;Window Title\x07" + // Non-notification OSC (must NOT emit bell!)
			"\x1b]52;c;aGVsbG8=\x07" + // Clipboard OSC (must NOT emit bell!)
			"\x07",
	)

	sigs := scanner.Feed(input)
	want := []Signal{
		{Type: "bell"},
		{Type: "osc", Code: 9, Body: "Approve tool?"},
		{Type: "osc", Code: 99, Body: "i=1:d=0;Question"},
		{Type: "osc", Code: 777, Body: "notify;AgentMux;Need input"},
		{Type: "osc", Code: 7501, Body: "waiting"},
		{Type: "bell"},
	}

	if !reflect.DeepEqual(sigs, want) {
		t.Fatalf("signals mismatch:\ngot:  %#v\nwant: %#v", sigs, want)
	}
}

func TestOSCScanner_ChunkedByteByByte(t *testing.T) {
	scanner := NewOSCScanner()

	stream := []byte("prefix\x1b]9;Split across\x1b\\mid\x07\x1b]777;notify;Hi\x07suffix")
	var got []Signal
	for i := 0; i < len(stream); i++ {
		got = append(got, scanner.Feed(stream[i:i+1])...)
	}

	want := []Signal{
		{Type: "osc", Code: 9, Body: "Split across"},
		{Type: "bell"},
		{Type: "osc", Code: 777, Body: "notify;Hi"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("chunked signals mismatch:\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestOSCScanner_SplitSTAndInterruptedOSC(t *testing.T) {
	scanner := NewOSCScanner()

	// Split at ESC before ']' and ESC before '\'
	var got []Signal
	got = append(got, scanner.Feed([]byte("abc\x1b"))...)
	got = append(got, scanner.Feed([]byte("]99;Body"))...)
	got = append(got, scanner.Feed([]byte("\x1b"))...)
	got = append(got, scanner.Feed([]byte("\\done"))...)
	// Interrupted OSC (CAN) followed by valid OSC 7501
	got = append(got, scanner.Feed([]byte("\x1b]9;aborted\x18\x1b]7501;ok\x07"))...)

	want := []Signal{
		{Type: "osc", Code: 99, Body: "Body"},
		{Type: "osc", Code: 7501, Body: "ok"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestOSCScanner_UTF8SafeC1Bytes(t *testing.T) {
	// Ensure UTF-8 bytes 0x9c / 0x9d inside multi-byte Chinese characters inside OSC body
	// are NOT treated as 8-bit C1 ST/OSC terminators.
	scanner := NewOSCScanner()
	// "请确认" contains UTF-8 bytes that include 0x9c/0x9d in general CJK ranges; test explicit 0xe8 0x9c 0x9d
	msg := "\x1b]9;请\xe8\x9c\x9d确认\x07"
	got := scanner.Feed([]byte(msg))
	if len(got) != 1 || got[0].Code != 9 || got[0].Body != "请\xe8\x9c\x9d确认" {
		t.Fatalf("unexpected UTF-8 OSC result: %#v", got)
	}
}

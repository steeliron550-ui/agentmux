package provider

import "regexp"

var AGYColors = []string{
	"#1565C0", // agy (acc1)
	"#E65100", // agy2 (acc2)
	"#8E24AA", // agy3 (acc3)
	"#00838F", // agy4 (acc4)
	"#C62828", // acc5
	"#2E7D32", // acc6
	"#4E342E", // acc7
}

var (
	agyCmdRe           = regexp.MustCompile(`^agy(\d*)$`)
	accDirRe           = regexp.MustCompile(`^acc(\d+)$`)
	accPathRe          = regexp.MustCompile(`agy-profiles/acc(\d+)`)
	presenceLockRe     = regexp.MustCompile(`/presence/([0-9a-zA-Z_-]+)\.lock$`)
	titleConvRe        = regexp.MustCompile(`--conversation=([0-9a-fA-F-]{8,})`)
	pbtxtTitleRe       = regexp.MustCompile(`title:"((?:[^"\\]|\\.)*)"`)
	procMaxDepth       = 4
	procMaxVisitedPIDs = 64
)

type AGYOptions struct {
	MainDir     string
	ProfilesDir string
	BinDir      string
	ProcRoot    string // defaults to "/proc"
}

type AGYProvider struct {
	mainDir     string
	profilesDir string
	binDir      string
	procRoot    string
	profiles    []Profile
}

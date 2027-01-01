package provider

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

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

func NewAGYProvider(opts AGYOptions) *AGYProvider {
	home, _ := os.UserHomeDir()
	if opts.MainDir == "" && home != "" {
		opts.MainDir = filepath.Join(home, ".gemini", "antigravity-cli")
	}
	if opts.ProfilesDir == "" && home != "" {
		opts.ProfilesDir = filepath.Join(home, ".local", "share", "agy-profiles")
	}
	if opts.BinDir == "" && home != "" {
		opts.BinDir = filepath.Join(home, ".local", "bin")
	}
	if opts.ProcRoot == "" {
		opts.ProcRoot = "/proc"
	}

	p := &AGYProvider{
		mainDir:     filepath.Clean(opts.MainDir),
		profilesDir: filepath.Clean(opts.ProfilesDir),
		binDir:      filepath.Clean(opts.BinDir),
		procRoot:    filepath.Clean(opts.ProcRoot),
	}
	p.profiles = p.discoverProfiles()
	return p
}

func (p *AGYProvider) Type() string { return "agy" }

func (p *AGYProvider) Profiles() []Profile {
	return append([]Profile(nil), p.profiles...)
}

func (p *AGYProvider) discoverProfiles() []Profile {
	profiles := []Profile{
		{
			ID:      "agy",
			Label:   "agy",
			Color:   AGYColors[0],
			DataDir: p.mainDir,
			Binary:  filepath.Join(p.binDir, "agy"),
		},
	}

	entries, err := os.ReadDir(p.profilesDir)
	if err != nil {
		return profiles
	}

	type accEntry struct {
		num int
		dir string
	}
	var found []accEntry
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		m := accDirRe.FindStringSubmatch(entry.Name())
		if len(m) != 2 {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil || n < 2 {
			continue
		}
		binPath := filepath.Join(p.binDir, fmt.Sprintf("agy%d", n))
		if st, err := os.Stat(binPath); err != nil || st.IsDir() {
			continue
		}
		found = append(found, accEntry{
			num: n,
			dir: filepath.Join(p.profilesDir, entry.Name()),
		})
	}

	sort.Slice(found, func(i, j int) bool { return found[i].num < found[j].num })
	for _, item := range found {
		id := fmt.Sprintf("agy%d", item.num)
		color := AGYColors[(item.num-1)%len(AGYColors)]
		profiles = append(profiles, Profile{
			ID:      id,
			Label:   id,
			Color:   color,
			DataDir: filepath.Clean(item.dir),
			Binary:  filepath.Join(p.binDir, id),
		})
	}
	return profiles
}

func (p *AGYProvider) profileByID(id string) *Profile {
	for i := range p.profiles {
		if p.profiles[i].ID == id {
			cp := p.profiles[i]
			return &cp
		}
	}
	return nil
}

func (p *AGYProvider) profileByDataDir(dir string) *Profile {
	clean := filepath.Clean(dir)
	for i := range p.profiles {
		if filepath.Clean(p.profiles[i].DataDir) == clean {
			cp := p.profiles[i]
			return &cp
		}
	}
	// Dynamically match accN even if wrapper wasn't scanned earlier
	if m := accPathRe.FindStringSubmatch(filepath.ToSlash(clean)); len(m) == 2 {
		id := "agy" + m[1]
		if prof := p.profileByID(id); prof != nil {
			return prof
		}
		n, _ := strconv.Atoi(m[1])
		color := AGYColors[0]
		if n >= 1 {
			color = AGYColors[(n-1)%len(AGYColors)]
		}
		return &Profile{
			ID:      id,
			Label:   id,
			Color:   color,
			DataDir: clean,
			Binary:  filepath.Join(p.binDir, id),
		}
	}
	return nil
}

func (p *AGYProvider) resolveAppDataDir(val string) string {
	if val == "" {
		return ""
	}
	if strings.HasPrefix(val, "~/") {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Clean(filepath.Join(home, val[2:]))
		}
	}
	if filepath.IsAbs(val) {
		return filepath.Clean(val)
	}
	// Relative --app_data_dir in agy is relative to ~/.gemini/ (parent of mainDir)
	base := filepath.Dir(p.mainDir)
	return filepath.Clean(filepath.Join(base, val))
}

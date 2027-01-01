package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BurntSushi/toml"
)

type ProjectInfo struct {
	Name         string `json:"name"`
	Host         string `json:"host,omitempty"`
	Path         string `json:"path"`
	ExpandedPath string `json:"expanded_path"`
	Worktrees    string `json:"worktrees,omitempty"`
	Color        string `json:"color,omitempty"`
}

type ProjectRegistry struct {
	Projects []ProjectInfo
	ByName   map[string]ProjectInfo
}

// LoadProjects parses ~/.cc/projects.toml. Missing file returns an empty registry.
func LoadProjects(path string) (*ProjectRegistry, error) {
	reg := &ProjectRegistry{
		ByName: make(map[string]ProjectInfo),
	}
	if path == "" {
		return reg, nil
	}
	path = ExpandPath(path)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return reg, nil
		}
		return nil, fmt.Errorf("read projects.toml %s: %w", path, err)
	}

	raw := make(map[string]struct {
		Host      string `toml:"host"`
		Path      string `toml:"path"`
		Worktrees string `toml:"worktrees"`
		Color     string `toml:"color"`
	})
	if _, err := toml.Decode(string(data), &raw); err != nil {
		return nil, fmt.Errorf("parse projects.toml %s: %w", path, err)
	}

	names := make([]string, 0, len(raw))
	for name := range raw {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		entry := raw[name]
		expanded := ""
		if entry.Path != "" {
			expanded = filepath.Clean(ExpandPath(entry.Path))
		}
		info := ProjectInfo{
			Name:         name,
			Host:         entry.Host,
			Path:         entry.Path,
			ExpandedPath: expanded,
			Worktrees:    entry.Worktrees,
			Color:        entry.Color,
		}
		reg.Projects = append(reg.Projects, info)
		reg.ByName[name] = info
	}

	return reg, nil
}

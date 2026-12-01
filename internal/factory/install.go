package factory

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func opencodeDir() string {
	if d := os.Getenv("OPENCODE_CONFIG_DIR"); d != "" {
		return d
	}
	x := os.Getenv("XDG_CONFIG_HOME")
	if x == "" {
		h, _ := os.UserHomeDir()
		x = filepath.Join(h, ".config")
	}
	return filepath.Join(x, "opencode")
}

func installedPath() string { return filepath.Join(dataDir(), "installed.txt") }

func installedList() []string {
	b, err := os.ReadFile(installedPath())
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func claudeDir() string {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".claude")
}

type installEntry struct {
	src    string // path inside the embedded FS (and inside a --link checkout)
	target string
	dir    bool
}

// installEntries lists everything `factory install` manages: opencode agents and commands
// (files), and skills (directories) for both Claude Code and opencode.
func installEntries() []installEntry {
	var out []installEntry
	for _, d := range []string{"agents", "commands"} {
		entries, _ := fs.ReadDir(opencodeFS, d)
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				out = append(out, installEntry{d + "/" + e.Name(), filepath.Join(opencodeDir(), d, e.Name()), false})
			}
		}
	}
	skills, _ := fs.ReadDir(opencodeFS, "skills")
	for _, e := range skills {
		if e.IsDir() {
			for _, base := range []string{filepath.Join(claudeDir(), "skills"), filepath.Join(opencodeDir(), "skills")} {
				out = append(out, installEntry{"skills/" + e.Name(), filepath.Join(base, e.Name()), true})
			}
		}
	}
	return out
}

func copyEmbeddedDir(src, target string) error {
	return fs.WalkDir(opencodeFS, src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(target, strings.TrimPrefix(strings.TrimPrefix(p, src), "/"))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		b, err := opencodeFS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
}

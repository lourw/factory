package factory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func writeInstalled(paths []string) {
	check(os.MkdirAll(dataDir(), 0o755))
	body := strings.Join(paths, "\n")
	if body != "" {
		body += "\n"
	}
	check(os.WriteFile(installedPath(), []byte(body), 0o644))
}

// cmdInstall writes the embedded agents/commands/skills into the opencode and Claude config dirs,
// or symlinks them from a source checkout with --link (edits then apply immediately).
// It never overwrites something it didn't install unless --force.
func cmdInstall(a Args) {
	owned := installedList()
	if a.Bools["uninstall"] {
		var keep []string
		for _, p := range owned {
			if err := os.RemoveAll(p); err == nil {
				fmt.Printf("removed  %s\n", p)
			} else {
				fmt.Printf("failed   %s: %v\n", p, err)
				keep = append(keep, p)
			}
		}
		writeInstalled(keep)
		return
	}
	link, linking := a.flag("link")
	if linking {
		abs, err := filepath.Abs(link)
		check(err)
		link = abs
	}
	entries := installEntries()
	if len(entries) == 0 {
		die("nothing embedded to install")
	}
	for _, e := range entries {
		check(os.MkdirAll(filepath.Dir(e.target), 0o755))
		if _, err := os.Lstat(e.target); err == nil && !contains(owned, e.target) && !a.Bools["force"] {
			fmt.Printf("skip     %s (exists and was not installed by factory; --force to overwrite)\n", e.target)
			continue
		}
		check(os.RemoveAll(e.target))
		if linking {
			src := filepath.Join(link, e.src)
			if _, err := os.Stat(src); err != nil {
				die("--link: %s not found", src)
			}
			check(os.Symlink(src, e.target))
			fmt.Printf("linked   %s -> %s\n", e.target, src)
		} else {
			if e.dir {
				check(copyEmbeddedDir(e.src, e.target))
			} else {
				b, err := opencodeFS.ReadFile(e.src)
				check(err)
				check(os.WriteFile(e.target, b, 0o644))
			}
			fmt.Printf("wrote    %s\n", e.target)
		}
		if !contains(owned, e.target) {
			owned = append(owned, e.target)
		}
	}
	writeInstalled(owned)
}

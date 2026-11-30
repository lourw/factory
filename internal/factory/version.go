package factory

import (
	"debug/buildinfo"
	"fmt"
	"regexp"
	"runtime/debug"
)

// pseudoVer matches Go module pseudo-versions, e.g. v0.0.0-20261130045653-468fbe85a103.
var pseudoVer = regexp.MustCompile(`^v\d+\.\d+\.\d+-(0\.)?\d{14}-[0-9a-f]{12}`)

// versionOf renders build info as a version: a tagged module version, else the
// 12-char vcs.revision (+dirty when vcs.modified=true), else "unknown".
func versionOf(bi *debug.BuildInfo) string {
	if bi == nil {
		return "unknown"
	}
	if v := bi.Main.Version; v != "" && v != "(devel)" && !pseudoVer.MatchString(v) {
		return v
	}
	rev, dirty := "", false
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return "unknown"
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if dirty {
		rev += "+dirty"
	}
	return rev
}

// selfVersion is this binary's version (debug.ReadBuildInfo).
func selfVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok || bi == nil {
		return "unknown"
	}
	return versionOf(bi)
}

// fileVersion reads a factory binary's version without running it.
func fileVersion(path string) (string, error) {
	bi, err := buildinfo.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("build info of %s: %w", path, err)
	}
	return versionOf(bi), nil
}

// cmdVersion prints this build's version.
func cmdVersion(a Args) {
	fmt.Println(selfVersion())
}

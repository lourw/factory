package factory

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"testing"
)

func TestVersionOf(t *testing.T) {
	setting := func(modified string) []debug.BuildSetting {
		s := []debug.BuildSetting{{Key: "vcs.revision", Value: "468fbe85a103a9cb1234567890abcdef01234567"}}
		if modified != "" {
			s = append(s, debug.BuildSetting{Key: "vcs.modified", Value: modified})
		}
		return s
	}
	cases := []struct {
		name string
		bi   *debug.BuildInfo
		want string
	}{
		{"tag", &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}, "v1.2.3"},
		{"devel", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}, Settings: setting("")}, "468fbe85a103"},
		{"devel dirty", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}, Settings: setting("true")}, "468fbe85a103+dirty"},
		{"pseudo", &debug.BuildInfo{Main: debug.Module{Version: "v0.0.0-20261130045653-468fbe85a103"}, Settings: setting("")}, "468fbe85a103"},
		{"nil", nil, "unknown"},
	}
	for _, c := range cases {
		if got := versionOf(c.bi); got != c.want {
			t.Errorf("%s: versionOf() = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestFileVersionTestBinary(t *testing.T) {
	got, err := fileVersion(os.Args[0])
	if err != nil {
		t.Fatalf("fileVersion(%s): %v", os.Args[0], err)
	}
	if got == "" {
		t.Fatalf("fileVersion(%s) returned an empty version", os.Args[0])
	}
}

func TestInstalledVersion(t *testing.T) {
	cur, err := fileVersion(os.Args[0])
	if err != nil {
		t.Fatalf("fileVersion(%s): %v", os.Args[0], err)
	}
	fi, err := os.Stat(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	r := &runner{exePath: os.Args[0], version: "other"}
	if v, ok := r.installedVersion(); !ok || v != cur {
		t.Errorf("new binary: got (%q, %v), want (%q, true)", v, ok, cur)
	}
	r = &runner{exePath: os.Args[0], version: cur, exeMod: fi.ModTime()}
	if v, ok := r.installedVersion(); ok {
		t.Errorf("same version: got (%q, true), want false", v)
	}
	r = &runner{exePath: filepath.Join(t.TempDir(), "missing"), version: cur}
	if v, ok := r.installedVersion(); ok {
		t.Errorf("missing binary: got (%q, true), want false", v)
	}
}

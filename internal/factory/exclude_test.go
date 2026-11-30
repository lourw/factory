package factory

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureExclude(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %s", out)
	}
	exclude := filepath.Join(dir, ".git", "info", "exclude")
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exclude, []byte("# keep\n.factory/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := "# keep\n.factory/*\n!.factory/history/\n"
	for i := 0; i < 2; i++ {
		ensureExclude(dir)
		b, _ := os.ReadFile(exclude)
		if string(b) != want {
			t.Fatalf("call %d: exclude = %q, want %q", i+1, b, want)
		}
	}
	if err := exec.Command("git", "-C", dir, "check-ignore", "-q", ".factory/factory.db").Run(); err != nil {
		t.Fatalf(".factory/factory.db should be ignored: %v", err)
	}
	if err := exec.Command("git", "-C", dir, "check-ignore", "-q", ".factory/history/001-x/item.json").Run(); err == nil {
		t.Fatalf(".factory/history/001-x/item.json should not be ignored")
	}
}

func TestFactoryIgnoreWarning(t *testing.T) {
	cases := []struct {
		name    string
		content *string // nil = no .gitignore at all
		warns   bool
	}{
		{name: "no gitignore"},
		{name: "unrelated rule", content: strPtr("node_modules/\n")},
		{name: "good pattern", content: strPtr(".factory/*\n!.factory/history/\n")},
		{name: "bare dir", content: strPtr(".factory/\n"), warns: true},
		{name: "bare name", content: strPtr(".factory\n"), warns: true},
		{name: "anchored dir", content: strPtr("/.factory/\n"), warns: true},
		{name: "anchored name", content: strPtr("/.factory\n"), warns: true},
		{name: "comment and spaces", content: strPtr("# x\n  .factory/  \n"), warns: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.content != nil {
				if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(*tc.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got := factoryIgnoreWarning(dir)
			if !tc.warns {
				if got != "" {
					t.Fatalf("factoryIgnoreWarning = %q, want empty", got)
				}
				return
			}
			if got == "" {
				t.Fatal("factoryIgnoreWarning = empty, want a warning")
			}
			for _, frag := range []string{".factory/*", "!.factory/history/"} {
				if !strings.Contains(got, frag) {
					t.Fatalf("warning %q missing %q", got, frag)
				}
			}
		})
	}
}

func strPtr(s string) *string { return &s }

package factory

import (
	"os"
	"os/exec"
	"path/filepath"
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

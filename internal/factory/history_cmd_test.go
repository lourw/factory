package factory

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestHistoryCmdExportAllFlag(t *testing.T) {
	s := newTestStore(t)
	it1 := addItem(s, "Merged one")
	s.setStatus(it1, "merged", "")
	addItem(s, "Still backlog")
	a := parseArgs([]string{"export", "--all"}, commands["history"].bools...)
	out := captureStdout(t, func() { historyCmd(s, a) })
	if want := "history: wrote 2 item(s) to .factory/history (commit it)\n"; out != want {
		t.Fatalf("got %q want %q", out, want)
	}
	a = parseArgs([]string{"export"}, commands["history"].bools...)
	if out := captureStdout(t, func() { historyCmd(s, a) }); !strings.Contains(out, "wrote 1 item(s)") {
		t.Fatalf("no --all: got %q", out)
	}
}

func TestHistoryCmdInitImport(t *testing.T) {
	src := newTestStore(t)
	it := addItem(src, "Merged one")
	src.setStatus(it, "merged", "")
	historyExport(src, false)

	empty := newTestStore(t)
	if out := captureStdout(t, func() { initImportHistory(empty, t.TempDir()) }); out != "" {
		t.Fatalf("no history dir: got %q want no output", out)
	}
	dst := newTestStore(t)
	out := captureStdout(t, func() { initImportHistory(dst, src.root) })
	if !strings.HasPrefix(out, "history: imported 1 item(s), skipped 0\n") {
		t.Fatalf("got %q", out)
	}
}

func TestHistoryCmdExportImport(t *testing.T) {
	a := newTestStore(t)
	it1 := addItem(a, "Merged one")
	a.setStatus(it1, "merged", "")
	it2 := addItem(a, "Still backlog")

	if n := historyExport(a, false); n != 1 {
		t.Fatalf("export merged: got %d want 1", n)
	}
	if !dirExists(historyItemDir(a.root, it1)) {
		t.Fatal("merged item not exported")
	}
	if dirExists(historyItemDir(a.root, it2)) {
		t.Fatal("backlog item exported without --all")
	}
	if !dirExists(filepath.Join(a.root, ".factory", "history", "_project")) {
		t.Fatal("project not exported")
	}
	if n := historyExport(a, true); n != 2 {
		t.Fatalf("export all: got %d want 2", n)
	}

	b := newTestStore(t)
	imp, skip, _ := historyImportFrom(b, a.root)
	if imp != 2 || skip != 0 {
		t.Fatalf("first import: %d %d", imp, skip)
	}
	if got := b.item(strconv.Itoa(it1.ID)); got.Title != "Merged one" {
		t.Fatalf("bad title: %q", got.Title)
	}
	imp, skip, _ = historyImportFrom(b, a.root)
	if imp != 0 || skip != 2 {
		t.Fatalf("second import: %d %d", imp, skip)
	}
}
